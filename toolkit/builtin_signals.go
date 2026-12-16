package toolkit

import "github.com/barryzxy/iotgo-mygo/tmaitools"

// signals 是「信号与时序」那三件共用的草稿值。
//
// 与 draft、nums、parts 同一条理由放在包级：换页重装不该把人算到一半的数丢掉。它另立一份
// 而不挤进 parts，是因为 parts 存的是「手上这颗元件是多少」，这里存的是「这条线上跑多快、
// 多久到位」——同一格里放两种问题，就又会碰上「换个电阻把供电改了」那种说不清是谁干的歪。
//
// 三组初值各挑一句能自己讲完的话：4-20 mA 用 12 mA 配 250 Ω，那既是标准量程的中点，又正好
// 是万用表能直接量到的 3 V；16 MHz 对 115200 的 16x 分不净（差 3.5 %），开局就让人看见这一件
// 要回答的其实不是「能不能」而是「差多少」；RC 用 1 kΩ 配 100 nF，τ 与拐角都落在不用换档就
// 读得清的档位上。全是定值，测试与截图才不会因为跑在哪一刻而变脸。
var signals = struct {
	low      float64
	high     float64
	milli    float64
	burden   float64
	clock    float64
	baud     float64
	overs    int
	bits     int
	ohm      float64
	farad    float64
	exponent int
}{
	low:    0,
	high:   100,
	milli:  12,
	burden: 250,
	clock:  16,
	baud:   115200,
	overs:  16,
	bits:   10,
	ohm:    1000,
	farad:  100,
	// 档位存的是电容指数的十分位（-12 pF、-9 nF、-6 µF），零值不是任何一档，所以必须给数。
	exponent: -9,
}

// signalSection 是「信号与时序」那三件：一条 4-20 mA 的回路、一路 UART 的波特率、一级 RC 的定时。
//
// 三件挨着放不是因为算法相同，而是因为问的是同一种事——「这条线上此刻该读到多少，多久才到位」：
// 回路那件把电流摊回工程量，波特率那件把时钟摊成位时间，RC 那件把电阻电容摊成秒。三件都只算不记，
// 读数一律不写回输入格。
//
// 这一节里有几处说法位是有意偏离面板默认串的，为的都是宿主那张「一个键只答得出一个意思」的词表。
// 两处是真撞车：Actual 在样板宿主里已被限流那件答成「实际电流」，于是波特率那行要了 Actual
// rate；Bits 已被位掩码那件答成「位串」，所以分压那件（见 builtin_circuit.go）把那一格叫 ADC
// resolution。另四处是防患：Divider、Error、Output、
// Span 单看都太泛，谁都可能再拿它指别的事，索性一起起成 Clock divider、Rate error、Divider output、
// Span percent 这样带主语的复合名。
func signalSection(tr translate) tmaitools.Section {
	return tmaitools.Section{
		ID: "signals", Name: tr("Signals & timing"),
		Tools: []tmaitools.Tool{
			// 图标取 gauge：这一件被打开的时候，人手上正对着现场那块表。
			{
				ID: "current-loop", Name: tr("4-20 mA loop"),
				Description: tr("Turn a loop current into percent of span and into the volts across the shunt."),
				Icon:        "gauge",
				Keywords:    []string{"4-20ma", "4-20 mA", "loop", "current loop", "transmitter", "span", "shunt", "burden", "process"},
				Build: func() {
					tmaitools.LoopTool(tr("4-20 mA loop"), &signals.low, &signals.high, &signals.milli, &signals.burden,
						tmaitools.LoopToolOptions{
							Low: tr("Range low"), High: tr("Range high"),
							Current: tr("Loop (mA)"), Burden: tr("Shunt (Ω)"),
							Reading: tr("Engineering value"), Span: tr("Span percent"), Volts: tr("Shunt (V)"),
							Copy: tr("Copy"),
							Bad:  tr("not a number"),
							Same: tr("range low and high are the same"),
							Open: tr("below 3.6 mA, the loop reads as open"),
							Full: tr("above 21 mA, the loop is past full scale"),
							Hint: tr("0 mA and 4 mA are different answers: a loop sitting at zero span still puts a voltage across the shunt."),
						})
				},
			},
			// 8x/16x/32x 与位数那几颗钮的脸是纯数字，不占说法位（同 E6/E12/E24 那三颗）。
			{
				ID: "baud-divider", Name: tr("UART baud divider"),
				Description: tr("Divide a clock down to a baud rate and read the error across a whole frame."),
				Icon:        "divide",
				Keywords:    []string{"uart", "baud", "baudrate", "divider", "prescaler", "clock", "xtal", "framing error", "oversampling"},
				Build: func() {
					tmaitools.BaudTool(tr("UART baud divider"), &signals.clock, &signals.baud, &signals.overs, &signals.bits,
						tmaitools.BaudToolOptions{
							Clock: tr("Clock (MHz)"), Target: tr("Target (bps)"),
							Oversampling: tr("Oversampling"), Bits: tr("Bits per frame"),
							Divider: tr("Clock divider"), Actual: tr("Actual rate"),
							Error: tr("Rate error"), Drift: tr("End-of-frame drift"),
							Copy: tr("Copy"),
							// 那一句「not a number above zero」与 LED 那件同字同意，直接共用宿主已有的词条。
							Bad:  tr("not a number above zero"),
							Wide: tr("the last bit would land past half a bit"),
							Hint: tr("A percentage says nothing about whether a frame breaks: the receiver samples the last bit mid-way."),
						})
				},
			},
			// pF/nF/µF 三颗钮的脸是单位符号，不过钩子；「Within 1 %」里那颗 % 后面没有字母，
			// 按 Go 的规则不算动词，中文那侧写「1 % 以内」也不会被词表守卫判成动词对不上。
			{
				ID: "rc-timing", Name: tr("RC filter timing"),
				Description: tr("Read the time constant, cut-off and settling time of one resistor-capacitor stage."),
				Icon:        "trending-down",
				Keywords:    []string{"rc", "filter", "cutoff", "cut-off", "time constant", "low pass", "settling", "debounce", "tau"},
				Build: func() {
					tmaitools.RCTool(tr("RC filter timing"), &signals.ohm, &signals.farad, &signals.exponent,
						tmaitools.RCToolOptions{
							Resistor: tr("Resistance (Ω)"), Capacitor: tr("Capacitance"), Unit: tr("Unit"),
							Tau:    tr("Time constant"),
							Cut:    tr("Cut-off frequency"),
							Settle: tr("Within 1 %"),
							Copy:   tr("Copy"),
							Bad:    tr("not a number above zero"),
							Hint:   tr("One stage rolls off at 6 dB an octave; a debounce wants the settling time, not the cut-off."),
						})
				},
			},
		},
	}
}

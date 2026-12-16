package toolkit

import "github.com/barryzxy/iotgo-mygo/tmaitools"

// parts 是「电路与元件」那两件共用的草稿值。
//
// 与 draft、nums 同一条理由放在包级：换页重装不该把人算到一半的数丢掉。它单独成一份而
// 不挤进 nums，是因为 nums 那几格存的是「一个待看的数」（uint64、uint32 各占其位），
// 而这里存的是手上那串灯的参数——两个 float64 撞进同一格，就成了「换个电阻把供电改了」。
//
// 初值挑一眼能读出故事的那一组：4.7 kΩ 四环是五道色各不相同的最短一串；12 V 串一只 2 V
// 的灯要 20 mA 正是 500 Ω，而 E24 上没有 500——开局就让人看见「该要多少」与「买得到哪颗」
// 不是一回事，那才是这一件存在的理由。
var parts = struct {
	ohm    float64
	rings  int
	supply float64
	drop   float64
	milli  float64
	series int
}{
	ohm:    4700,
	rings:  4,
	supply: 12,
	drop:   2,
	milli:  20,
	series: 24,
}

// circuitSection 是「电路与元件」那一节的两件：色环电阻与 LED 限流电阻。
//
// 两件挨着放不是因为算的是同一道题，而是因为它们是同一个人的一次工作：照色环认出手上
// 那颗是几，再决定该买一颗几的。两件都各占自己的格子，共用的只有那条欧姆定律。
//
// 有两处字段标题故意不与面板默认串同名：阻值那一行报的是 Band value、功耗那一行报的是
// Power dissipated。宿主那张词表是一个键只答得出一个意思，而 Value 在进制那件里是「数值」、
// Power 在浮点那件里是「幂」——沿用默认串，中文界面上 LED 的功耗就会印成「幂」。
func circuitSection(tr translate) tmaitools.Section {
	return tmaitools.Section{
		ID: "circuits", Name: tr("Circuits & parts"),
		Tools: []tmaitools.Tool{
			// 图标取 waypoints 而不是 palette：那一排要讲的是「几段依次排开的环」，
			// 而调色板已经被上面色值那一件占走了同一个意思（同一件事必须只有一枚图标）。
			{
				ID: "resistor-colour", Name: tr("Resistor colour codes"),
				Description: tr("Write a resistance as colour bands and read the range they allow."),
				Icon:        "waypoints",
				Keywords:    []string{"resistor", "colour code", "color code", "bands", "rings", "ohm", "tolerance", "smd"},
				Build: func() {
					tmaitools.ResistorTool(tr("Resistor colour codes"), &parts.ohm, &parts.rings, tmaitools.ResistorToolOptions{
						Input: tr("Resistance"), Rings: tr("Rings"),
						Four: tr("4 rings"), Five: tr("5 rings"),
						Value: tr("Band value"), Tolerance: tr("Tolerance"), Range: tr("Range"),
						Copy:  tr("Copy"),
						Bad:   tr("not a resistance (4.7k, 4k7, 10R)"),
						Small: tr("too small for these rings"),
						Big:   tr("too large for these rings"),
						Hint:  tr("The letter stands where the point goes: 4k7 is 4.7 kΩ and 0m5 is half a milliohm."),
					})
				},
			},
			// E6、E12、E24 三颗钮的脸不过钩子：那是标准号，两桌写的是同一串（同 BCD、CRC）。
			{
				ID: "led-resistor", Name: tr("LED dropping resistor"),
				Description: tr("Size the series resistor for an LED and round it to a stock E series value."),
				Icon:        "lightbulb",
				Keywords:    []string{"led", "dropping resistor", "series resistor", "current limiting", "forward voltage", "e12", "ohm's law"},
				Build: func() {
					tmaitools.LedTool(tr("LED dropping resistor"), &parts.supply, &parts.drop, &parts.milli, &parts.series,
						tmaitools.LedToolOptions{
							Supply: tr("Supply (V)"), Forward: tr("LED drop (V)"), Current: tr("Target (mA)"),
							Series: tr("Series"),
							Needed: tr("Needed"), Standard: tr("Standard"),
							Actual: tr("Actual"), Power: tr("Power dissipated"),
							Copy: tr("Copy"),
							Bad:  tr("not a number above zero"),
							Low:  tr("supply is not above the LED drop"),
							Hint: tr("Rounds up to a value you can buy: a dimmer LED outlives an overdriven one."),
						})
				},
			},
		},
	}
}

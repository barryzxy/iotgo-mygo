package toolkit

import "github.com/barryzxy/iotgo-mygo/tmaitools"

// heat 是「功率与发热」那四件共用的草稿值。
//
// 与 draft、nums、parts、signals 同一条理由放在包级：换页重装不该把人算到一半的数丢掉。
// 它另立一份而不挤进 parts，是因为 parts 存的是「手上这颗电阻是几、那串灯要多少毫安」，
// 这里存的是「它吃掉多少瓦、烧到多少度」——同一样东西的两个问法撞进一格，就会出现
// 「调了一下结温，把限流那页的供电改了」。
//
// 两组初值挑的是同一个人的同一次算账：5 V 落在 1 kΩ 上是 25 mW，对 0805 的 125 mW 只占两成，
// 开局就让人看见「这一颗不烫」是怎么来的；结温那件挑一颗 1.2 W 的稳压器、62.5 °C/W 的 θJA、
// 40 °C 的机箱——115 °C 对 125 °C 只剩十度，那一句「还剩几度」比一个漂亮的余量更需要被看见。
// 全是定值，测试与截图才不会因为跑在哪一刻而变脸。
//
// 降压那四格不复用 heat.volts：12 V 进 5 V 出说的是一块板的输入轨，与「5 V 落在 1 kΩ 上」
// 的那一个 5 只是撞了个数。1 A 配 500 kHz、三成纹波要的是一颗 19 µH 的感，峰值 1.15 A——
// 开局就让人看见「比额定电流留余量」那句要比的是后一个数。
//
// 电池那五格同样各立：2000 mAh 配 80 mA 活动、两成五的占比、2 mA 休眠、九成效率，说的
// 是同一台产品，但它和降压那件的负载电流不是一回事——一个是轨上持续的安培，一个是电芯里
// 摊开的毫安。两成五的占比把续航落在三个半天上，而纯休眠那一档一下跳到一个月有余：那正是
// 这一件最该被看见的一行差值。
var heat = struct {
	volts     float64
	ohms      float64
	pkg       int
	watts     float64
	theta     float64
	ambient   float64
	limit     float64
	buckVin   float64
	buckVout  float64
	buckIout  float64
	buckFreq  float64
	buckRip   int
	batCap    float64
	batActive float64
	batDuty   float64
	batSleep  float64
	batEff    float64
}{
	volts: 5,
	ohms:  1000,
	// 0805 是板上最常见的那一档，也是 tmaitools 那一侧认不得的档位退回的那一格。
	pkg:     2,
	watts:   1.2,
	theta:   62.5,
	ambient: 40,
	limit:   125,
	// 500 kHz 与三成纹波是 datasheet 上那一栏最常给的组合；档位认不得的数会退回 30，
	// 所以初值直接写 30 而不是留零——留零会先被夹一次再开机，框里那排钮亮着的就不是人
	// 以为选中的那一颗。
	buckVin:  12,
	buckVout: 5,
	buckIout: 1,
	buckFreq: 500,
	buckRip:  30,
	// 两毫安的休眠电流是「活动占比不满一百」才看得见的那一半账，把它填成零会让第三行
	// 与第二行读成同一个数——本件正是靠那一行的差值说话的。
	batCap:    2000,
	batActive: 80,
	batDuty:   25,
	batSleep:  2,
	batEff:    90,
}

// heatSection 是「功率与发热」那四件：一颗电阻扛不扛得住，一颗芯片会烧到多少度，
// 一路降压要哪颗电感，一块电池能撑多久。
//
// 头两件是一对而不是两道题：额定功率那件从电压与阻值算出瓦数，再对封装的额定点比一比；
// 结温那件要的就是那一个瓦数，把它乘上热阻加到环境上，报出离上限还剩几度。中间那个数在
// datasheet 上是分开写的两行，算错的从来是把它们加错了一格，所以这里让两件各占自己的格子、
// 各答各的问题，只共用「耗散功率」这一个说法——那正是人从上一页抄到下一页的那个数。
//
// 后两件是同一双手往下问的两句话：降压那件问的是「这一路要绕几匝」，电池那件问的是
// 「这一路能跑几天」。它们不共用输入——轨上的安培与电芯里的毫安是两个记账口径，接在
// 一起会让人一改负载电流就把续航那页的休眠电流也改掉。共用的只有那条口径本身：先摊成
// 一个能说的平均数，再拿它去比一个上限（磁芯的饱和电流、电芯的容量）。
//
// 说法位有一处是有意复用而不是新立：功率那件的读数行与结温那件的输入格同名同义（Power
// dissipated），宿主那张词表就答一次。0402/0603/0805/1206/2512 那五颗钮的脸是型号，
// °C/W 与 °C 是单位，都不过钩子（同 pF/nF/µF、E6/E12/E24）；降压那排的 20/30/40 同理。
// 电池那四个单位词（h/d/mo/y）倒是过钩子：它们不是贴在格子后面的单位，而是嵌在一句读数
// 里的词，中文写「83.72 小时 · 3.49 天」才读得下去，写成「83.72 h · 3.49 d」是半中半西。
func heatSection(tr translate) tmaitools.Section {
	return tmaitools.Section{
		ID: "heat", Name: tr("Power & heat"),
		Tools: []tmaitools.Tool{
			// 图标取 flame 而不是 zap：那一排要讲的是「这颗会烫」，电闪的那一枚归别的用处；
			// 电阻的额定值是热的问题，不是耐压的问题（耐压那一行虽然也算给你）。
			{
				ID: "resistor-power", Name: tr("Resistor power rating"),
				Description: tr("Read the watts a resistor burns and compare them with its package rating."),
				Icon:        "flame",
				Keywords:    []string{"power", "watt", "dissipation", "package", "0805", "rating", "derating", "overload", "smd"},
				Build: func() {
					tmaitools.ResistorPowerTool(tr("Resistor power rating"), &heat.volts, &heat.ohms, &heat.pkg,
						tmaitools.ResistorPowerToolOptions{
							Volt: tr("Voltage (V)"), Ohms: tr("Resistance (Ω)"), Packages: tr("Package"),
							Dissipated: tr("Power dissipated"), Rated: tr("Rated power"),
							Share: tr("Share of rating"), Ceiling: tr("Max voltage"),
							Copy: tr("Copy"),
							// 那两句报错与色环、限流那两件同字同意，直接共用宿主已有的词条。
							Bad:    tr("not a number above zero"),
							NotOhm: tr("not a resistance (4.7k, 4k7, 10R)"),
							Over:   tr("above the rated power"),
							Hint:   tr("Ratings are quoted free air at 70 °C; a packed board and a hot track both cut them down."),
						})
				},
			},
			// 图标取 thermometer：那一件读的就是温度，而 gauge 已被回路那件占走（它读的是
			// 现场那块表的工程量）。Limit 那一格是人从 datasheet 抄来的上限，不是这一件算的。
			{
				ID: "thermal-junction", Name: tr("Junction temperature"),
				Description: tr("Add a dissipated power's rise across the thermal resistance to the ambient."),
				Icon:        "thermometer",
				Keywords:    []string{"thermal", "junction", "theta", "theta ja", "thermal resistance", "ambient", "headroom", "derating", "150c"},
				Build: func() {
					tmaitools.JunctionTool(tr("Junction temperature"), &heat.watts, &heat.theta, &heat.ambient, &heat.limit,
						tmaitools.JunctionToolOptions{
							Power: tr("Power dissipated"), Theta: tr("Theta (°C/W)"),
							Ambient: tr("Ambient (°C)"), Limit: tr("Limit (°C)"),
							Junction: tr("Junction (°C)"), Headroom: tr("Headroom"),
							Copy: tr("Copy"),
							Bad:  tr("not a number above zero"),
							Over: tr("junction is past the limit"),
							Hint: tr("Theta-JA is measured on the datasheet's own board: a copper pour under the part buys most of the margin back."),
						})
				},
			},
			// 图标取 arrow-down 而不是 zap：这一件讲的是把高压搬到低压，而 zap 已被压降那件
			// 占走（它说的是线上丢掉的功率）。20/30/40 三颗钮的脸是百分数，不过钩子。
			{
				ID: "buck-inductor", Name: tr("Buck inductor size"),
				Description: tr("Size the inductor of a step-down rail and read the peak current its core has to survive."),
				Icon:        "arrow-down",
				Keywords:    []string{"buck", "step down", "inductor", "ripple current", "duty cycle", "switching frequency", "saturation", "ccm"},
				Build: func() {
					tmaitools.BuckTool(tr("Buck inductor size"), &heat.buckVin, &heat.buckVout, &heat.buckIout,
						&heat.buckFreq, &heat.buckRip, tmaitools.BuckToolOptions{
							Vin: tr("Input voltage (V)"), Vout: tr("Output voltage (V)"),
							Iout: tr("Load current (A)"), Freq: tr("Switching frequency (kHz)"),
							Ripple:        tr("Current ripple (%)"),
							Duty:          tr("Duty cycle"),
							Inductance:    tr("Inductance"),
							RippleCurrent: tr("Ripple current"),
							PeakCurrent:   tr("Peak current"),
							Copy:          tr("Copy"),
							Bad:           tr("not a number above zero"),
							Under:         tr("input is not above the output"),
							Hint:          tr("Continuous conduction only: a light load that drops past half the ripple leaves the figure explaining nothing."),
						})
				},
			},
			// 图标取 battery 而不是 battery-charging：这一件算的是能用多久，不是还剩多少格电，
			// 后面那半句得靠一颗没画在这里的充电器。h/d/mo/y 四个单位词过钩子的理由见分节注释。
			{
				ID: "battery-runtime", Name: tr("Battery runtime"),
				Description: tr("Average an active and a sleep current over their share of the day and read how long a cell lasts."),
				Icon:        "battery",
				Keywords:    []string{"battery", "runtime", "endurance", "sleep current", "duty", "average current", "mah", "lipo", "standby"},
				Build: func() {
					tmaitools.BatteryTool(tr("Battery runtime"), &heat.batCap, &heat.batActive, &heat.batDuty,
						&heat.batSleep, &heat.batEff, tmaitools.BatteryToolOptions{
							Capacity: tr("Capacity (mAh)"), Active: tr("Active current (mA)"),
							Duty:  tr("Active share (%)"),
							Sleep: tr("Sleep current (mA)"), Eff: tr("Efficiency (%)"),
							Average: tr("Average current"), Runtime: tr("Runtime"),
							Standby: tr("Sleep only"),
							Hour:    tr("h"), Day: tr("d"),
							Month: tr("mo"), Year: tr("y"),
							Copy: tr("Copy"),
							Bad:  tr("not a number above zero"),
							Pct:  tr("not a percentage from 0 to 100"),
							Hint: tr("Capacity is quoted fresh at a tenth of its rate; cold weather and a short run both take a cut first."),
						})
				},
			},
		},
	}
}

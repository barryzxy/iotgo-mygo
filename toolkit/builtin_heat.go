package toolkit

import "github.com/barryzxy/iotgo-mygo/tmaitools"

// heat 是「功率与发热」那两件共用的草稿值。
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
var heat = struct {
	volts   float64
	ohms    float64
	pkg     int
	watts   float64
	theta   float64
	ambient float64
	limit   float64
}{
	volts: 5,
	ohms:  1000,
	// 0805 是板上最常见的那一档，也是 tmaitools 那一侧认不得的档位退回的那一格。
	pkg:     2,
	watts:   1.2,
	theta:   62.5,
	ambient: 40,
	limit:   125,
}

// heatSection 是「功率与发热」那两件：一颗电阻扛不扛得住，一颗芯片会烧到多少度。
//
// 两件是一对而不是两道题：额定功率那件从电压与阻值算出瓦数，再对封装的额定点比一比；
// 结温那件要的就是那一个瓦数，把它乘上热阻加到环境上，报出离上限还剩几度。中间那个数在
// datasheet 上是分开写的两行，算错的从来是把它们加错了一格，所以这里让两件各占自己的格子、
// 各答各的问题，只共用「耗散功率」这一个说法——那正是人从上一页抄到下一页的那个数。
//
// 说法位有一处是有意复用而不是新立：功率那件的读数行与结温那件的输入格同名同义（Power
// dissipated），宿主那张词表就答一次。0402/0603/0805/1206/2512 那五颗钮的脸是型号，
// °C/W 与 °C 是单位，都不过钩子（同 pF/nF/µF、E6/E12/E24）。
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
		},
	}
}

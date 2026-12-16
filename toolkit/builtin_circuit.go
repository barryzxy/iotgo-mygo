package toolkit

import "github.com/barryzxy/iotgo-mygo/tmaitools"

// parts 是「电路与元件」那八件共用的草稿值。
//
// 与 draft、nums 同一条理由放在包级：换页重装不该把人算到一半的数丢掉。它单独成一份而
// 不挤进 nums，是因为 nums 那几格存的是「一个待看的数」（uint64、uint32 各占其位），
// 而这里存的是手上那串灯的参数——两个 float64 撞进同一格，就成了「换个电阻把供电改了」。
//
// 初值挑一眼能读出故事的那一组：4.7 kΩ 四环是五道色各不相同的最短一串；12 V 串一只 2 V
// 的灯要 20 mA 正是 500 Ω，而 E24 上没有 500——开局就让人看见「该要多少」与「买得到哪颗」
// 不是一回事，那才是这一件存在的理由。
//
// 分压那三格不复用 ohm：30 k 与 10 k 是分压比的两臂，与色环那件的「手上这颗是几」同名不同
// 事，共用一格就会在人调分压比时把上面那排颜色改掉。10 V 分进 5 V 满量程的 ADC，落点正好
// 是码值中间，四行读数一眼对得上。
//
// 串并联那一格是一串字而不是一个数，所以它不与任何一格共用：并联那件吃的是「手上这一列」，
// 把它塞进 draft.text 会让人一调并联合计就把上面大小写、URL 那几页的字改掉。初值挑两颗
// 10 k 配一颗 5 k：并成 2.5 k、串成 25 k，两头都是不用计算器也能对上的数。
//
// 贴片码那一格也不与色环那一格共用阻值：一个吃数、一个吃丝印上那串字，而「472」被面板
// 悄悄写成「4700」就把人从料盘上抄下来的那一种写法抹掉了。取档那件的阻值与系列同样另立
// 两格——它与限流那件问的不是同一颗电阻，共用会让人在这一页换个 E 系列就改掉上面那排灯。
//
// 晶振那两格电容不复用上面的任何一格：它们说的是「这两颗瓷片要买几 pF」，与限流那件借的
// 同一张 E 档表在这里读的是电容。20 pF 配 5 pF 杂散要的正是 30 pF，而 E12 上没有 30 这一档
// ——开局就把「算出来」与「焊得上去」之间那 1.5 pF 摆在人眼前。
//
// 运放那三只电阻另立四格：它们是「这一级放大几倍」的参数，与分压那件的两臂同名不同事，
// 共用会让人在调增益时把上面那排 ADC 码改掉。10 k 配 100 k 是同相的十一倍，也是反相的
// 十倍——换一颗钮就看见那个「1 +」值多少，而 0.25 V 进去 2.75 V 出来还在量程里。
var parts = struct {
	ohm       float64
	rings     int
	supply    float64
	drop      float64
	milli     float64
	series    int
	vin       float64
	top       float64
	bottom    float64
	scale     float64
	divBits   int
	listOhms  string
	smd       string
	esOhm     float64
	esSeries  int
	cryLoad   float64
	cryStray  float64
	crySeries int
	opaMode   int
	opaRg     float64
	opaRf     float64
	opaVin    float64
}{
	ohm:    4700,
	rings:  4,
	supply: 12,
	drop:   2,
	milli:  20,
	series: 24,
	vin:    10,
	top:    30000,
	bottom: 10000,
	scale:  5,
	// 12 位是这一串最常被问到的那一档：2048 那个中点码值能让人一眼看出分压落在全量程哪儿。
	divBits:  12,
	listOhms: "10k, 10k, 5k",
	// 472 是料盘上最常见的那一位：47 后面补两个零，一眼就能核对上「倍率是最后一位」。
	smd: "472",
	// 5 k 落在 E24 的 4.7 k 与 5.1 k 之间且偏上：开局就让人看见「要的」与「买得到的」
	// 差着那 2 %，而换到 E6 时下邻会跳到另一颗。
	esOhm:    5000,
	esSeries: 24,
	// 瓷片九成买 E12，所以档位开局就停在 12 而不是跟着限流那件走 24：那颗 30 pF 要的
	// 正是「这一档根本没有，得取 33」。
	cryLoad:   20,
	cryStray:  5,
	crySeries: 12,
	// 接法的零值就是同相，与走线那件的内外层同样不必写出来；输入留 0.25 V 是为了让
	// 输出那一行在两种接法下都不越出常见的 3.3 V 轨。
	opaMode: 0,
	opaRg:   10000,
	opaRf:   100000,
	opaVin:  0.25,
}

// circuitSection 是「电路与元件」那一节的八件：色环电阻、LED 限流电阻、串联合计与并联、
// 电阻分压器、贴片丝印码、E 系列取档、晶振负载电容与运放增益。
//
// 前四件挨着放不是因为算的是同一道题，而是因为它们是同一个人的一次工作：照色环认出手上
// 那颗是几，再决定该买一颗几的，而买不到那个数的时候手上往往有几颗能并起来的——并联那一件
// 正是「Needed 与 Standard 不是一回事」的下一步。分压那件排在末位，因为它要的是同一双手的
// 下一步——两颗电阻已经焊上，现在要读的是它分出来的那个电压会被 ADC 看成几。四件都各占自己
// 的格子，共用的只有那条欧姆定律。
//
// 贴片码与取档那两件接在最后，是这双手换了一张表：前者把料盘上那三位数读成阻值（板上的
// 电阻九成没有色环），后者把「要几 k」折成「哪一排买得到」。它们与前面共用的只有那张
// 档位表和那句「4k7 的写法」，读数各算各的。
//
// 晶振那件再往下走一步：E 档表在这里读的是电容而不是电阻，而它要回答的也不只是「两颗几
// pF」——第四行那句「装上去差了多少」才是频率牵引的账。运放那件收在这节末尾，因为它是
// 这一节的分水岭：前面七件算的都是无源的一维账，这一件开始要把「芯片自己定的那两样」
// （带宽与压摆）摆在读数之外，而它借的仍是上面那两只电阻的写法与那张档位表。
//
// 有两处字段标题故意不与面板默认串同名：阻值那一行报的是 Band value、功耗那一行报的是
// Power dissipated。宿主那张词表是一个键只答得出一个意思，而 Value 在进制那件里是「数值」、
// Power 在浮点那件里是「幂」——沿用默认串，中文界面上 LED 的功耗就会印成「幂」。分压那件的
// 输出行同样要了 Divider output 而不是 Output，理由见 builtin_signals.go 的分节注释。
// 贴片那件的读数行倒是敢用 Resistance：它与色环那一格的标题说的是同一个量。运放那件的
// 输出行按同一条理由写成 Output (V)——它给的是伏特数，与输入那格 Input (V) 配成一对，
// 比单挂一个太泛的 Output 更像这一行自己的名字。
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
			// 图标取 merge 而不是 split：那一排要讲的是「几颗并成一条」，而 split 已经被
			// 下面的分压那件占走（两臂把一条轨分开），两枚图标各管一件事。
			{
				ID: "resistor-parallel", Name: tr("Resistors in parallel"),
				Description: tr("Add a list of resistors up in parallel and in series, and read how many were counted."),
				Icon:        "merge",
				Keywords:    []string{"parallel", "series", "resistor", "combine", "network", "equivalent", "bleeder", "ohm"},
				Build: func() {
					tmaitools.ParallelTool(tr("Resistors in parallel"), &parts.listOhms, tmaitools.ParallelToolOptions{
						Input: tr("Resistances"), Parallel: tr("Parallel"), SeriesTotal: tr("Series total"),
						Read: tr("Resistors read"),
						Copy: tr("Copy"),
						Bad:  tr("not a resistance (4.7k, 4k7, 10R)"),
						Few:  tr("write at least two resistances"),
						Hint: tr("Points divide, commas separate: 4.7k is one resistor and 4,7k is two."),
					})
				},
			},
			// 图标取 split 而不是 trending-down：那一排要讲的是「一条轨被两臂分在中间」，
			// 往下走的那条曲线是 builtin_signals.go 里 RC 那件的意思，两枚图标各管一件事。
			// 8/10/12/16 那四颗钮的脸是纯数字，不占说法位（同 E6/E12/E24）。
			{
				ID: "voltage-divider", Name: tr("Resistor voltage divider"),
				Description: tr("Read what two resistors divide down to, and the ADC code that voltage lands on."),
				Icon:        "split",
				Keywords:    []string{"voltage divider", "divider", "bleeder", "adc", "scale", "ratiometric", "pull down"},
				Build: func() {
					tmaitools.DividerTool(tr("Resistor voltage divider"), &parts.vin, &parts.top, &parts.bottom,
						&parts.scale, &parts.divBits, tmaitools.DividerToolOptions{
							Vin: tr("Input (V)"), Top: tr("Top R1 (Ω)"), Bottom: tr("Bottom R2 (Ω)"),
							Scale:      tr("Full scale (V)"),
							Resolution: tr("ADC resolution"),
							Out:        tr("Divider output"), Ratio: tr("Divider ratio"),
							Bleeder: tr("Bleeder current"), Code: tr("ADC code"),
							Copy: tr("Copy"),
							Bad:  tr("not a number or resistance"),
							Over: tr("output is above the ADC full scale"),
							Hint: tr("A stiff divider wastes current, a lazy one sags under the sampling input: read the bleeder against both."),
						})
				},
			},
			// 图标取 square-code 而不是 waypoints：色环那一排讲的是「几段依次排开的环」，
			// 这一排讲的是芯片丝印上刻着的那一串字——同一颗电阻的两个名字得有两枚脸。
			{
				ID: "smd-code", Name: tr("SMD resistance code"),
				Description: tr("Turn an SMD mark into a resistance and a resistance into the code that fits on it."),
				Icon:        "square-code",
				Keywords:    []string{"smd", "marking", "code", "resistor", "472", "r marking", "eia-96", "jumper"},
				Build: func() {
					tmaitools.SmdCodeTool(tr("SMD resistance code"), &parts.smd, tmaitools.SmdCodeToolOptions{
						Input: tr("SMD code"), Value: tr("Resistance"),
						Three: tr("3 digit"), Four: tr("4 digit"), RMark: tr("R marking"),
						Copy: tr("Copy"),
						Bad:  tr("not a code (472, 4R7, 000)"),
						Hint: tr("Two figures plus a multiplier: 472 is 47 with two zeros after it, and 000 is a jumper."),
					})
				},
			},
			// E6、E12、E24 三颗钮的脸与限流那件同样不过钩子：那是标准号，两桌写的是同一串。
			// 图标取 rows-3：那一排是买得到的档位表，取的是最近的一行；list-ordered 说的是
			// BCD 那两个数位一组，merge 说的是并起来，都不能再借一次。
			{
				ID: "e-series", Name: tr("E series stock value"),
				Description: tr("Round the resistance you need to the closest one a series actually sells."),
				Icon:        "rows-3",
				Keywords:    []string{"e series", "e6", "e12", "e24", "preferred number", "stock", "round", "deviation"},
				Build: func() {
					tmaitools.ESeriesTool(tr("E series stock value"), &parts.esOhm, &parts.esSeries, tmaitools.ESeriesToolOptions{
						Input: tr("Needed"), Series: tr("Series"),
						Standard: tr("Standard"), Below: tr("One step below"),
						Above: tr("One step above"), Dev: tr("Deviation"),
						Copy: tr("Copy"),
						Bad:  tr("not a resistance (4.7k, 4k7, 10R)"),
						Hint: tr("The ladder is what a reel comes on: the exact figure is usually the one you cannot order."),
					})
				},
			},
			// 图标取 gem：石英晶体本是一块切过的晶片，那一枚说的是「晶」，而 square-activity
			// 已被 PWM 占走（它讲的是波形）、clock 归 Unix 时间那件（它讲的是时刻）。
			// E6、E12、E24 三颗钮的脸沿用限流那件：标准号不过钩子。
			{
				ID: "crystal-load", Name: tr("Crystal load capacitors"),
				Description: tr("Split a crystal's load capacitance into two chips and read what the stock pair gives back."),
				Icon:        "gem",
				Keywords:    []string{"crystal", "oscillator", "load capacitance", "cl", "shunt capacitor", "stray", "pulling", "e12", "np0"},
				Build: func() {
					tmaitools.CrystalTool(tr("Crystal load capacitors"), &parts.cryLoad, &parts.cryStray, &parts.crySeries,
						tmaitools.CrystalToolOptions{
							Load: tr("Load capacitance (pF)"), Stray: tr("Stray capacitance (pF)"),
							Series:   tr("Series"),
							Each:     tr("Each to ground"),
							Standard: tr("Standard"),
							Actual:   tr("Actual Cl"),
							Off:      tr("Off target"),
							Copy:     tr("Copy"),
							Bad:      tr("not a number above zero"),
							Under:    tr("Cl is not above the stray capacitance"),
							Hint:     tr("The stray figure is an estimate of the board, so round the pair rather than trust it; a C0G/NP0 die holds its value."),
						})
				},
			},
			// 图标取 triangle-right：运放在图面上就是那个三角形，而它在这节里是唯一的——
			// play 说的是开始，chevron 说的是翻页，都不该被一次增益借用。
			// 同相与反相两颗钮的脸过钩子：那是两个要读的词，不是型号。
			{
				ID: "opamp-gain", Name: tr("Op amp gain"),
				Description: tr("Read one resistor pair as a gain, in decibels and at the output, and say which way the input impedance goes."),
				Icon:        "triangle-right",
				Keywords:    []string{"op amp", "operational amplifier", "gain", "non-inverting", "inverting", "decibel", "feedback", "input impedance", "virtual ground"},
				Build: func() {
					tmaitools.OpAmpTool(tr("Op amp gain"), &parts.opaMode, &parts.opaRg, &parts.opaRf, &parts.opaVin,
						tmaitools.OpAmpToolOptions{
							Mode: tr("Configuration"), NonInverting: tr("Non-inverting"),
							Inverting: tr("Inverting"),
							Ground:    tr("Rg to ground (Ω)"), Input: tr("Rin from source (Ω)"),
							Feed: tr("Rf feedback (Ω)"), Signal: tr("Input (V)"),
							Gain: tr("Gain"), Db: tr("Gain (dB)"),
							Out:     tr("Output (V)"),
							Zin:     tr("Input impedance"),
							ZinHigh: tr("set by the op amp"),
							Copy:    tr("Copy"),
							BadOhm:  tr("not a resistance (4.7k, 4k7, 10R)"),
							BadNum:  tr("not a number"),
							Hint:    tr("The pair sets the gain; the bandwidth and slew rate are the chip's, and they close the door long before the resistors do."),
						})
				},
			},
		},
	}
}

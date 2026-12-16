package toolkit

import "github.com/barryzxy/iotgo-mygo/tmaitools"

// copper 是「导线与 PCB」那四件共用的草稿值。
//
// 与 draft、nums、parts、signals、heat 同一条理由放在包级：换页重装不该把人算到一半的数丢掉。
//
// 四件各占自己的格子，谁也不跟谁共用——它们吃的都是电流，但问的是四件事：买线要问号数，
// 布线要问压降，画板要问线宽，打孔要问载流。把「线径那件的安培」接到「压降那件的安培」上，
// 就会出现「在上一页试了个极限电流，下一页的压降跟着变」那种说不清是谁干的歪。
//
// 初值挑的是同一次活计：14 号线（2.08 平方）配 5 A 走 10 米，是手上有线规表的人真会去比的
// 一组数；走线那件用 1 A、10 °C、外层 1 oz——那条曲线在每一本应用笔记里都写成「大约 0.3 毫米」，
// 开局就让人看见库与笔记算的是同一个数；过孔挑 0.3 孔 25 µm 镀铜，是常规六层板最普通的一档。
// 全是定值，测试与截图才不会因为跑在哪一刻而变脸。
var copper = struct {
	awg        int
	amps       float64
	metres     float64
	section    float64
	supply     float64
	traceAmps  float64
	traceRise  int
	traceOz    int
	traceLayer int
	hole       float64
	plating    float64
	viaRise    int
}{
	awg: 14,
	// 5 A / 10 米 / 1.5 平方 / 12 V：那一个来回是 0.23 Ω，压降近一伏、占比快十成，
	// 开局就把「低压远距离供电到底亏在哪」摆出来。
	amps:    5,
	metres:  10,
	section: 1.5,
	supply:  12,
	// 走线那件的铜厚与层号存的是档位下标：1 是 1 oz，0 是外层，都是板上最常见的那一档。
	traceAmps: 1,
	traceRise: 10,
	traceOz:   1,
	// 过孔那两格是工艺参数：0.3 的成孔配 25 µm 镀铜，是常规板厂不加价的默认值。
	hole:    0.3,
	plating: 25,
	viaRise: 10,
}

// wireSection 是「导线与 PCB」那四件：买多粗的线、这根线亏多少伏、板上要画多宽的线、
// 打一个孔过得去几安。
//
// 四件是一条链而不是四道题：线规那件把号数换成截面，压降那件拿截面算损耗，走线那件反过来
// 由电流要截面，过孔那件把孔壁摊平再交给同一条曲线。前两件讲「线」，后两件讲「板」，
// 但用的是同一根物理线索——铜的截面决定它能带多少电、又吃掉多少电压。
//
// 两处口径要说明。一是单位与型号不进说法位：AWG 号、°C、oz、mil、mm、µm 这些在两桌语言里
// 写的是同一串（同 pF/nF/µF、0402/0603/0805）。二是过孔那件用的不是某厂商手册那条经验式，
// 而是「把孔壁剪开摊平成一段走线」再套 IPC-2221：那条经验式把手上的孔径与镀铜一代就得出
// 上千安，显然少了一层单位换算；摊平这一路算出的 1.8 A 与走线那件可以直接对看，
// 两页不会互相打脸。
func wireSection(tr translate) tmaitools.Section {
	return tmaitools.Section{
		ID: "wire", Name: tr("Wire & PCB"),
		Tools: []tmaitools.Tool{
			// 图标取 cable：这一件讲的是线本身。载流那一句故意不说——各种经验表的
			// 差动能到三倍，宁可让人去查自己那一行的出处。
			{
				ID: "wire-gauge", Name: tr("Wire gauge (AWG)"),
				Description: tr("Turn an AWG size into its diameter, section, circular mils and resistance per metre."),
				Icon:        "cable",
				Keywords:    []string{"awg", "wire gauge", "diameter", "circular mils", "cross section", "stranded", "solid"},
				Build: func() {
					tmaitools.AwgTool(tr("Wire gauge (AWG)"), &copper.awg,
						tmaitools.AwgToolOptions{
							Sizes: tr("AWG size"), Diameter: tr("Wire diameter"),
							Section: tr("Cross section"), Mils: tr("Circular mils"),
							PerMetre: tr("Resistance per m"), Metric: tr("Nearest metric"),
							Copy: tr("Copy"),
							Hint: tr("Sizes come from the definition, not a table; every three gauges roughly double the resistance."),
						})
				},
			},
			// 图标取 zap：亏掉的那一伏。压降与损耗是这一件的全部输出，所以不取 trending-down
			//（那一枚已被分压器占走，讲的是「越往后越小」而不是「电没了」）。
			{
				ID: "wire-drop", Name: tr("Copper wire drop"),
				Description: tr("Add up the loop resistance of a run and read its voltage drop, share of supply and loss."),
				Icon:        "zap",
				Keywords:    []string{"voltage drop", "wire drop", "loop", "run length", "copper", "power loss", "supply"},
				Build: func() {
					tmaitools.WireDropTool(tr("Copper wire drop"), &copper.amps, &copper.metres, &copper.section, &copper.supply,
						tmaitools.WireDropToolOptions{
							Amps: tr("Current (A)"), Length: tr("Length (m)"),
							Area: tr("Cross section (mm²)"), Supply: tr("Supply (V)"),
							Loop: tr("Loop resistance"), Drop: tr("Voltage drop"),
							Share: tr("Share of supply"), Loss: tr("Power lost"),
							Copy: tr("Copy"),
							// 那一句报错与色环、限流那几件同字同意，直接共用宿主已有的词条。
							Bad:  tr("not a number above zero"),
							Hint: tr("The loop is there and back, so the run length counts twice; copper at 20 °C."),
						})
				},
			},
			// 图标取 circuit-board：那一件画的正是板上的线。外层与内层两颗钮的脸是层名，
			// 10/20/30 °C 与 0.5/1/2/3 oz 是档位，都不进说法位。
			{
				ID: "trace-width", Name: tr("PCB trace width"),
				Description: tr("Solve IPC-2221 for the trace width a current and an allowed temperature rise need."),
				Icon:        "circuit-board",
				Keywords:    []string{"pcb", "trace width", "ipc-2221", "ipc 2221", "copper weight", "external layer", "internal layer", "oz"},
				Build: func() {
					tmaitools.TraceWidthTool(tr("PCB trace width"), &copper.traceAmps, &copper.traceRise, &copper.traceOz, &copper.traceLayer,
						tmaitools.TraceWidthToolOptions{
							Amps: tr("Current (A)"), Rise: tr("Rise (°C)"),
							Copper: tr("Copper (oz)"), Layers: tr("Layer"),
							External: tr("External"), Internal: tr("Internal"),
							Area: tr("Trace area"), WidthMil: tr("Width (mil)"), WidthMM: tr("Width (mm)"),
							Copy: tr("Copy"),
							Bad:  tr("not a number above zero"),
							Hint: tr("IPC-2221's own curve: it is a starting point, not a certification — a part that must pass asks the board house."),
						})
				},
			},
			// 图标取 circle-dot：那正是过孔俯视图——一圈焊盘中间一个孔。
			{
				ID: "via-current", Name: tr("Via current capacity"),
				Description: tr("Unroll a plated via into an equivalent trace and read how much current it carries."),
				Icon:        "circle-dot",
				Keywords:    []string{"via", "plated hole", "barrel", "plating", "current capacity", "drill", "unrolled"},
				Build: func() {
					tmaitools.ViaCurrentTool(tr("Via current capacity"), &copper.hole, &copper.plating, &copper.viaRise,
						tmaitools.ViaCurrentToolOptions{
							Hole: tr("Hole (mm)"), Plating: tr("Plating (µm)"), Rise: tr("Rise (°C)"),
							Width: tr("Unrolled width"), Area: tr("Barrel area"),
							Amps: tr("Current capacity"),
							Copy: tr("Copy"),
							Bad:  tr("not a number above zero"),
							Hint: tr("The barrel is read as an unfolded outer-layer trace; the planes it crosses carry some heat away as well."),
						})
				},
			},
		},
	}
}

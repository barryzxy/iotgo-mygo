package toolkit

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/tmaitools"
	"github.com/egoist/mygo/ui"
)

// TestBuiltinDraws 钉内置目录接得上。目录校验在 tmaitools 那边，这一包只能从页面
// 那一头触发：Page 装配那一趟会 check 整份目录，图标名写错、id 撞号都在这里 panic，
// 不等人选到那一行才露馅。逐件再各画一遍，是因为签名记错属于编译期，把 label 传空、
// 把宿主指针传成 nil 这一类只在真画的那一趟才炸。
func TestBuiltinDraws(t *testing.T) {
	groups := Builtin(Options{})
	var section, tool string
	ui.Render(func() {
		tmaitools.Page(&section, &tool, groups, tmaitools.PageOptions{})
	}, 400, 600, 1)

	n := 0
	for _, g := range groups {
		var tools []tmaitools.Tool
		tools = append(tools, g.Tools...)
		for _, sec := range g.Sections {
			tools = append(tools, sec.Tools...)
		}
		for _, tl := range tools {
			n++
			if tl.Build == nil {
				t.Errorf("builtin tool %q has no panel", tl.ID)
				continue
			}
			build := tl.Build
			t.Run(tl.ID, func(t *testing.T) { ui.Render(build, 400, 600, 1) })
		}
	}
	// 少一件多半是拼接时漏了一整个 Section：页面不会报错，只是那一档点不出东西。
	if n < 47 {
		t.Errorf("Builtin has %d tools, want the forty-seven panels it ships with", n)
	}
}

// TestBuiltinAsksHost 钉「换语言就整扇换语言」这条承诺：钩子把每句换成一个记号，目录
// 里给人看的字就得全是那个记号，且每一句都确实经过钩子。会漏的是各件 Options 里那些字
// ——它们只在 Build 画那一趟才要，忘了接钩子的话页面照画、英文照留，测试不看一眼就发现不了。
func TestBuiltinAsksHost(t *testing.T) {
	seen := map[string]bool{}
	groups := Builtin(Options{T: func(text string) string {
		seen[text] = true
		return "◼"
	}})
	for _, g := range groups {
		if g.Name != "◼" {
			t.Errorf("group %q is the library's own words: %q", g.ID, g.Name)
		}
		check := func(tools []tmaitools.Tool, section string) {
			for _, tl := range tools {
				// 七件的名字本来就是专名，两桌写的是同一串，故不过钩子（见 Builtin 的注释）。
				switch tl.Name {
				case "IEEE 754", "CRC", "Base64", "SHA-256", "BCD", "Varint", "ASCII":
				default:
					if tl.Name != "◼" {
						t.Errorf("tool %q (in %s) keeps the library's name: %q", tl.ID, section, tl.Name)
					}
				}
				if tl.Description != "◼" {
					t.Errorf("tool %q (in %s) keeps the library's words: %q", tl.ID, section, tl.Description)
				}
				build := tl.Build
				ui.Render(func() { build() }, 420, 620, 1)
			}
		}
		check(g.Tools, g.Name)
		for _, sec := range g.Sections {
			if sec.Name != "◼" {
				t.Errorf("section %q keeps the library's words: %q", sec.ID, sec.Name)
			}
			check(sec.Tools, sec.Name)
		}
	}
	// 每类挑几句代表性的：分节标题、面板里的字段名、按钮、报错句，各有一处接不上就红。
	for _, want := range []string{
		"Codec", "Numbers & bits", "Encoding", "Text & pattern", "Digest & time",
		"Base converter", "Bit mask", "Byte order", "Hex dump", "URL escape", "JSON format", "Regex tester", "Unix time",
		"Letter case", "Chinese uppercase figures", "UPPER", "lower", "Swap", "Title", "Sentence",
		"Number", "Amount", "Digits", "not a number to read",
		"Rounded to the fen; up to 12 digits before the point.",
		"Value", "Read as", "Dec", "Copy", "bit", "Fill", "Width", "Bytes", "Byte",
		"not a hex number", "Exp", "Frac", "Class", "normalized", "Dump", "Frame",
		"Nothing to dump yet", "Algorithm", "On wire", "Type bytes to checksum",
		"Encode", "Decode", "Query value", "Whole URL", "Direction", "Minify", "Valid",
		"Pattern", "%d matches", "Text to hash", "Unix seconds", "Date (UTC)", "Now", "use %s",
		// 后四件各挑几句：它们的名字有不过钩子的（BCD、Varint），所以更要钉字段与报错。
		"Programmer calculator", "Programmer", "Operation", "Operand", "Shift by", "Signed", "Result",
		"%d bits set", "not a number (0x hex, 0b binary, 0o octal)",
		"Shifts are masked on both ends; a negative goes in as two's complement.",
		"CIDR block", "IPv4 address", "Prefix", "Netmask", "Broadcast", "Wildcard", "First host",
		"Last host", "%d addresses, %d usable", "put the /prefix in its own box",
		"a /31 links two hosts, a /32 is the one address",
		"Pack decimal digits into bytes and read packed bytes back as digits.",
		"BCD → decimal", "decimal → BCD", "a BCD digit is above 9", "only decimal digits here",
		"Two digits to a byte, the high half first; an odd count is padded on the left.",
		"Read a variable length integer out of a byte string, or write one into it.",
		"varint → number", "number → varint", "%d bytes", "%d left over",
		`the last byte still says "more coming"`, "that number needs more than 64 bits",
		"The low seven bits are the number; the high bit says more bytes follow.",
		// 再后两件同样只钉字段与报错：ASCII 的名字是专名，色值那件里 Hex、RGB、HSL
		// 三颗读数名也留默认，光看 Name 抓不到漏接钩子的那一句。
		"Color", "Hex or rgb()", "Luminance", "not a color I can read",
		"Accepts #rgb, #rgba, #rrggbb, #rrggbbaa and rgb()/rgba().",
		"Read one color as hex, rgb(), hsl() and relative luminance.",
		"Code", "Character", "Number → character", "Character → number",
		"Char", "Name", "printable", "Control codes",
		"not a code (0–127, or 0x 0b 0o)", "one character only", "beyond ASCII (0–127)",
		"The number box takes 27, 0x1B or U+001B; the character box takes one glyph.",
		"Spread one code point into decimal, hex, its bits, glyph and abbreviation.",
		// 最后两件同前：阻值那件的报错分三处（读不出、装不下、太大），限流那件分两处
		// （读不出、供电不够），少接一处就有一句中文永远出不来。Band value 与
		// Power dissipated 是有意偏离面板默认串的两句——宿主的词表里 Value 归进制、
		// Power 归浮点，撞上去中文界面就会把功耗印成「幂」。
		"Circuits & parts", "Resistor colour codes", "Resistance", "Rings", "4 rings", "5 rings",
		"Band value", "Tolerance", "Range", "not a resistance (4.7k, 4k7, 10R)", "too small for these rings",
		"too large for these rings",
		"The letter stands where the point goes: 4k7 is 4.7 kΩ and 0m5 is half a milliohm.",
		"Write a resistance as colour bands and read the range they allow.",
		"LED dropping resistor", "Supply (V)", "LED drop (V)", "Target (mA)", "Series",
		"Needed", "Standard", "Actual", "Power dissipated", "not a number above zero",
		"supply is not above the LED drop",
		"Rounds up to a value you can buy: a dimmer LED outlives an overdriven one.",
		"Size the series resistor for an LED and round it to a stock E series value.",
		// 分压那件接在电路一节的末位：它的报错分两处（读不出、超过满量程），读数四行各有各的
		// 说法位，其中 Divider output 与 Divider ratio 是有意偏离默认串 Output/Ratio 的。
		"Resistor voltage divider", "Input (V)", "Top R1 (Ω)", "Bottom R2 (Ω)", "Full scale (V)",
		"ADC resolution", "Divider output", "Divider ratio", "Bleeder current", "ADC code",
		"not a number or resistance", "output is above the ADC full scale",
		"A stiff divider wastes current, a lazy one sags under the sampling input: read the bleeder against both.",
		"Read what two resistors divide down to, and the ADC code that voltage lands on.",
		// 贴片码与取档那两件接在电路一节的末位：两者的报错句式不同（一个认丝印、一个认阻值），
		// 所以各钉一句。阻值、Needed、Standard 与 Copy 都沿用前面已有词条，不再钉第二遍；
		// E6/E12/E24 三颗钮的脸是标准号，不过钩子。
		"SMD resistance code", "SMD code", "3 digit", "4 digit", "R marking",
		"not a code (472, 4R7, 000)",
		"Two figures plus a multiplier: 472 is 47 with two zeros after it, and 000 is a jumper.",
		"Turn an SMD mark into a resistance and a resistance into the code that fits on it.",
		"E series stock value", "One step below", "One step above", "Deviation",
		"The ladder is what a reel comes on: the exact figure is usually the one you cannot order.",
		"Round the resistance you need to the closest one a series actually sells.",
		// 信号那三件是一整个新分节，少接一句就是那一格在中文界面上留英文。回路那件除了与
		// 进制那件共用的「not a number」还有三句报错，各指一处（量程两端相同、低到像断线、
		// 高过满量程）；波特率把误差摊到「位」所以有两句，RC 只有一句——它的三行读数全从
		// 同一个式子来，读不出时无话可分。
		"Signals & timing",
		"4-20 mA loop", "Range low", "Range high", "Loop (mA)", "Shunt (Ω)",
		"Engineering value", "Span percent", "Shunt (V)", "not a number",
		"range low and high are the same", "below 3.6 mA, the loop reads as open",
		"above 21 mA, the loop is past full scale",
		"0 mA and 4 mA are different answers: a loop sitting at zero span still puts a voltage across the shunt.",
		"Turn a loop current into percent of span and into the volts across the shunt.",
		"UART baud divider", "Clock (MHz)", "Target (bps)", "Oversampling", "Bits per frame",
		"Clock divider", "Actual rate", "Rate error", "End-of-frame drift",
		"the last bit would land past half a bit",
		"A percentage says nothing about whether a frame breaks: the receiver samples the last bit mid-way.",
		"Divide a clock down to a baud rate and read the error across a whole frame.",
		"RC filter timing", "Resistance (Ω)", "Capacitance", "Unit", "Time constant",
		"Cut-off frequency", "Within 1 %",
		"One stage rolls off at 6 dB an octave; a debounce wants the settling time, not the cut-off.",
		"Read the time constant, cut-off and settling time of one resistor-capacitor stage.",
		// 并联合计插在电路那一节：它吃的是一串字而不是一个数，所以除了「这项读不成阻值」还有
		// 「只读到一颗」那一句——小数逗号被写成两颗时，那是唯一看得见的证据。
		"Resistors in parallel", "Resistances", "Parallel", "Series total", "Resistors read",
		"write at least two resistances",
		"Points divide, commas separate: 4.7k is one resistor and 4,7k is two.",
		"Add a list of resistors up in parallel and in series, and read how many were counted.",
		// PWM 是信号那节的第四件：它比前三件多一句报错——占空比敲到 150 仍读得出一个数，
		// 越界得由这一件自己说；那三行时长则要填了频率才画得出来。
		"PWM duty cycle", "Voltage (V)", "Duty (%)", "Frequency (Hz)", "Average (V)",
		"Period", "On time", "Off time", "duty is above 100 %",
		"The average only holds where the load filters it itself; a switching loss sees the shape, not the mean.",
		"Average a duty cycle over its amplitude and split one period into on and off time.",
		// 功率与发热是新添的一节，两件是一对：额定那件的报错分三处（读不出、不是阻值、超了
		// 额定），结温那件分两处（读不出、顶到上限）——环境那一格认负数是本件读法的差别，
		// 读不出时仍归那一句「不是数」，不为它另立一词。
		"Power & heat", "Resistor power rating", "Package", "Rated power", "Share of rating",
		"Max voltage", "above the rated power",
		"Ratings are quoted free air at 70 °C; a packed board and a hot track both cut them down.",
		"Read the watts a resistor burns and compare them with its package rating.",
		"Junction temperature", "Theta (°C/W)", "Ambient (°C)", "Limit (°C)", "Junction (°C)",
		"Headroom", "junction is past the limit",
		"Theta-JA is measured on the datasheet's own board: a copper pour under the part buys most of the margin back.",
		"Add a dissipated power's rise across the thermal resistance to the ambient.",
		// 导线与 PCB 是新添的一节，四件里只有三件会报错：线规那件满盘是档位，读不出东西来。
		// 压降、走线、过孔三件的「读不出正数」与限流那件同字同意，词表里不再钉第二遍，
		// 但字段名各钉一句——它们只要有一处忘了接钩子，中文界面就留一句英文。
		"Wire & PCB", "Wire gauge (AWG)", "AWG size", "Wire diameter", "Cross section",
		"Circular mils", "Resistance per m", "Nearest metric",
		"Sizes come from the definition, not a table; every three gauges roughly double the resistance.",
		"Turn an AWG size into its diameter, section, circular mils and resistance per metre.",
		"Copper wire drop", "Length (m)", "Cross section (mm²)", "Loop resistance", "Voltage drop",
		"Share of supply", "Power lost",
		"The loop is there and back, so the run length counts twice; copper at 20 °C.",
		"Add up the loop resistance of a run and read its voltage drop, share of supply and loss.",
		"PCB trace width", "Rise (°C)", "Copper (oz)", "Layer", "External", "Internal",
		"Trace area", "Width (mil)", "Width (mm)",
		"IPC-2221's own curve: it is a starting point, not a certification — a part that must pass asks the board house.",
		"Solve IPC-2221 for the trace width a current and an allowed temperature rise need.",
		"Via current capacity", "Hole (mm)", "Plating (µm)", "Unrolled width", "Barrel area",
		"Current capacity",
		"The barrel is read as an unfolded outer-layer trace; the planes it crosses carry some heat away as well.",
		"Unroll a plated via into an equivalent trace and read how much current it carries.",
		// 反查与单位那两件接在导线一节的末位：两件共用同一句「读不出长度」，故只钉一遍；
		// 反查那件的层名、铜厚、温升与三行读数名全部沿用走线那件已有的词条，字段里只剩
		// 输入框那一句要问宿主——它说的是「一串带单位的字」，与上面「读不出正数」不是一回事。
		"Trace current by width", "Trace width (mil or mm)",
		"Same curve, other direction: the width is a fact on the board, the amps are still an estimate.",
		"Read an existing trace width back into the current it carries at an allowed rise.",
		"Board length units", "Length (mil, mm, µm, in or oz)", "In mil", "In millimetres",
		"In micrometres", "In inches", "In copper ounces",
		"not a length (15mil, 0.38mm, 2oz)",
		"One ounce is the 35 µm layer, so the fab's third unit for a length is a thickness too.",
		"Read one board length as mils, millimetres, microns, inches and copper ounces.",
		// 晶振与运放接在电路一节的末位：只有「Cl 没高过杂散」那一句是新立的报错，其余两句
		// 与阻值、读不出正数同字同意，词表里不再钉第二遍。E6/E12/E24 与 8/10/12/16 那几排钮的
		// 脸是标准号，不过钩子；同相与反相两颗倒是词，得钉。
		"Crystal load capacitors", "Load capacitance (pF)", "Stray capacitance (pF)",
		"Each to ground", "Actual Cl", "Off target", "Cl is not above the stray capacitance",
		"The stray figure is an estimate of the board, so round the pair rather than trust it; a C0G/NP0 die holds its value.",
		"Split a crystal's load capacitance into two chips and read what the stock pair gives back.",
		"Op amp gain", "Configuration", "Non-inverting", "Inverting",
		"Rg to ground (Ω)", "Rin from source (Ω)", "Rf feedback (Ω)",
		"Gain", "Gain (dB)", "Output (V)", "Input impedance", "set by the op amp",
		"The pair sets the gain; the bandwidth and slew rate are the chip's, and they close the door long before the resistors do.",
		"Read one resistor pair as a gain, in decibels and at the output, and say which way the input impedance goes.",
		// 降压与电池接在功率那一节的末位：那件的三行读数与这四格单位都得跟着语言走，因为
		// h/d/mo/y 不是贴在格子后面的单位，而是嵌在整句读数里的词——中文要读成「3.49 天」。
		"Buck inductor size", "Input voltage (V)", "Output voltage (V)", "Load current (A)",
		"Switching frequency (kHz)", "Current ripple (%)", "Duty cycle",
		"Inductance", "Ripple current", "Peak current", "input is not above the output",
		"Continuous conduction only: a light load that drops past half the ripple leaves the figure explaining nothing.",
		"Size the inductor of a step-down rail and read the peak current its core has to survive.",
		"Battery runtime", "Capacity (mAh)", "Active current (mA)", "Active share (%)",
		"Sleep current (mA)", "Efficiency (%)", "Average current", "Runtime", "Sleep only",
		"h", "d", "mo", "y", "not a percentage from 0 to 100",
		"Capacity is quoted fresh at a tenth of its rate; cold weather and a short run both take a cut first.",
		"Average an active and a sleep current over their share of the day and read how long a cell lasts.",
		// 协议与总线是新添的一节：功能码与异常码两件共用「读不出一个字节」那一句，词表里
		// 不再钉第二遍；两张表里的规范名与成因由 TestBuiltinWordsEveryTableTerm 兜住，
		// 这里各钉几句字段、报错与整句说明——少接一处就是那一格在中文界面上留英文。
		// 两排钮的标题各叫 Common codes 与 Common exceptions：裸的 Common 在宿主词表里
		// 已归网段那件，一个键答不出两个意思。
		"Protocols & buses", "Modbus function code", "Function code", "Common codes", "Data area",
		"Common exceptions", "Per request", "Coils (0x)", "Holding registers (4x)", "%d read, %d written",
		"the high bit is set, so this is the exception response of that code",
		"no such function code in the standard",
		"65 to 72 and 100 to 110 belong to the manufacturer: the device's own manual outranks this table.",
		"Read a function byte as its name, its data area and how many objects one request carries.",
		"Modbus exception code", "Failed function code", "Exception code", "Reply bytes",
		"Typical cause", "an ACK comes back as the request itself, same code and same data",
		"these two come from the gateway, not from the slave behind it",
		"no such exception code in the standard",
		"Read a failed code and an exception byte as the reply frame and what usually causes it.",
		"Modbus ASCII LRC", "Payload bytes", "Frame to check", "Bytes with LRC", "ASCII line",
		"Computed LRC", "LRC in the frame", "%02X computed, %02X in the frame",
		"the ASCII driver ends the line with CR and LF",
		"a frame needs at least an address and an LRC",
		"Compute the LRC of a payload, or check the one an ASCII frame already carries.",
		"MQTT topic filter", "Topic", "Filter", "Levels", "+ has to fill a whole level",
		"# has to be the last level", "the filter matches that topic",
		"topics starting with $ are reserved; use $SYS/ for broker stats",
		"Split a topic into levels and check whether a subscription filter would match it.",
		"OPC UA node id", "Node id", "Namespace", "Identifier", "Server index",
		"nsu= gives a URI, not an index; the server's namespace array holds the number",
		"not a node id (ns=2;i=42)",
		"Split a node id into its form, its namespace and the identifier to copy back.",
	} {
		if !seen[want] {
			t.Errorf("Builtin never asked the host to word %q", want)
		}
	}
}

// TestBuiltinKeepsEnglishOnEmpty 钉那句「钩子答空就用原文」：demo 的构造器给函数字段塞的是
// 反射来的桩，它一句也不答。空字当译文用会把 label 抹掉，而那几个件对空 label 是 panic。
func TestBuiltinKeepsEnglishOnEmpty(t *testing.T) {
	groups := Builtin(Options{T: func(string) string { return "" }})
	if groups[0].Name != "Codec" {
		t.Errorf("an empty answer replaced the name: %q", groups[0].Name)
	}
	ui.Render(func() { groups[0].Sections[0].Tools[0].Build() }, 420, 620, 1)
}

// TestBuiltinWordsEveryTableTerm 钉两张表里的每一句都过了钩子。表住在 tmaitools 那边、
// 词表这边是三十来句写死的字面量（宿主的翻译目录只认字面量，遍历表的调用它看不见），
// 两边漂了不会崩，只会让中文界面夹出一句英文——没人会为此回去改词表，所以由测试来追。
func TestBuiltinWordsEveryTableTerm(t *testing.T) {
	terms := mbTerms(func(text string) string { return text })
	for _, row := range tmaitools.ModbusFunctions() {
		if _, ok := terms[row.Name]; !ok {
			t.Errorf("function code %02d is named %q, which the word map never asks about", row.Code, row.Name)
		}
	}
	for _, row := range tmaitools.ModbusExceptions() {
		if _, ok := terms[row.Name]; !ok {
			t.Errorf("exception %02d is named %q, which the word map never asks about", row.Code, row.Name)
		}
		if _, ok := terms[row.Cause]; !ok {
			t.Errorf("exception %02d says %q, which the word map never asks about", row.Code, row.Cause)
		}
	}
}

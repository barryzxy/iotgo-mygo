package tmaitools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件查的是 Modbus 的功能码：抓包读到一帧，第一个字节之后那个数是什么，
// 或者写程序时想知道「读保持寄存器」该发哪一码。
//
// 表只收规范里那一圈（01–18 里被定义的那些），不收厂商自定义段——65 到 72 与
// 100 到 110 是留给用户自己的，各家填的东西不一样，编进表里就成了假数据。
// 高位置着的那半（0x81 起）不是新码，是同一码的异常响应，所以它回的是底下一码
// 的名字，另外补一句说明，而不是另立十四行。

// 数据表区那一列。记法（0x/1x/3x/4x）是规范与各家 PLC 手册共用的写法，不进语言；
// 与它同行的那句词（线圈、寄存器）归宿主，所以这里只存档位号。
const (
	mbAreaNone = iota
	mbAreaCoil
	mbAreaDiscrete
	mbAreaInput
	mbAreaHolding
	mbAreaBoth
	mbAreaStatus
)

// ModbusFunction 是功能码表里的一行：一码、它的规范名、落在哪一区、一次最多几个对象。
//
// Alt 只用得上一次——读写那一码的写个数与读个数不同（125 与 121），别处的零就是没有第二个数。
type ModbusFunction struct {
	Code    int
	Name    string
	Area    int
	Max     int
	MaxRead int
}

// ModbusFunctions 是那张表，顺序就是面板上那一排的次序。
//
// 上限取的是规范里那四个数：位对象一次 2000（线圈与离散输入），写多个线圈 1968，
// 寄存器读 125、写 123，读写那一码读 125 写 121。它们来自一帧最多 256 字节这件事，
// 抄错一位就是「程序在小批量时好好的，一次多要几个就报错」那一类查半天的坑。
func ModbusFunctions() []ModbusFunction {
	return []ModbusFunction{
		{Code: 1, Name: "Read Coils", Area: mbAreaCoil, Max: 2000},
		{Code: 2, Name: "Read Discrete Inputs", Area: mbAreaDiscrete, Max: 2000},
		{Code: 3, Name: "Read Holding Registers", Area: mbAreaHolding, Max: 125},
		{Code: 4, Name: "Read Input Registers", Area: mbAreaInput, Max: 125},
		{Code: 5, Name: "Write Single Coil", Area: mbAreaCoil, Max: 1},
		{Code: 6, Name: "Write Single Register", Area: mbAreaHolding, Max: 1},
		{Code: 7, Name: "Read Exception Status", Area: mbAreaStatus},
		{Code: 8, Name: "Diagnostics", Area: mbAreaNone},
		{Code: 11, Name: "Get Comm Event Counter", Area: mbAreaNone},
		{Code: 12, Name: "Get Comm Event Log", Area: mbAreaNone},
		{Code: 15, Name: "Write Multiple Coils", Area: mbAreaCoil, Max: 1968},
		{Code: 16, Name: "Write Multiple Registers", Area: mbAreaHolding, Max: 123},
		{Code: 17, Name: "Report Server ID", Area: mbAreaNone},
		{Code: 22, Name: "Mask Write Register", Area: mbAreaHolding, Max: 1},
		{Code: 23, Name: "Read/Write Multiple Registers", Area: mbAreaBoth, Max: 121, MaxRead: 125},
		{Code: 24, Name: "Read FIFO Queue", Area: mbAreaInput},
	}
}

// mbCommon 是那一排钮上的六颗：读四类各一颗，写单个与写多个各一颗。
//
// 只摆这几个不是表里只有这些，而是那一排要落在一条能看清的宽度里；
// 冷僻的码（诊断、事件日志、屏蔽写）由上面那格直接敲。
var mbCommon = []int{1, 2, 3, 4, 5, 6, 15, 16}

// mbByte 把那一格读成一个字节：认 3、03、0x03、0X03，也认 131 与 0x83。
//
// 两种记法都认是因为抓包窗口与手册各写一种——只认十六进制会让人在「03」被读成三、
// 「0x03」被读成三、而「3」什么都不是的那种规则里绕不出来。十进制优先，
// 所以 03 与 3 是同一个数；要显式指十六进制就写 0x。
func mbByte(text string) (int, error) {
	t := strings.Join(strings.Fields(text), "")
	if t == "" {
		return 0, fmt.Errorf("tmaitools: no byte")
	}
	base := 10
	if len(t) > 2 && t[0] == '0' && (t[1] == 'x' || t[1] == 'X') {
		base, t = 16, t[2:]
	}
	v, err := strconv.ParseUint(t, base, 8)
	if err != nil {
		return 0, fmt.Errorf("tmaitools: %q is not a byte", text)
	}
	return int(v), nil
}

// mbRow 按号找表里那一行，认不得的回 nil。零与越界的号同样回 nil——0 没有定义。
func mbRow(code int) *ModbusFunction {
	for _, row := range ModbusFunctions() {
		if row.Code == code {
			got := row
			return &got
		}
	}
	return nil
}

// mbBase 把一码收成它的功能码本身：高位置着的（0x81 起）是异常响应，底下那一码才是问的事。
func mbBase(code int) int {
	if code >= 128 {
		return code - 128
	}
	return code
}

// mbTerm 查一句表里的话的译文：键是库内那句英文原话，答不出就用回原文。
//
// 换词表由宿主拼（toolkit 那一层逐条过它的钩子），因为库没有自己的翻译器，
// 而这里要换的是三十来句表里的话，摊成 Options 字段会把说法位撑成第二张表。
func mbTerm(terms map[string]string, text string) string {
	if got := terms[text]; got != "" {
		return got
	}
	return text
}

// mbArea 把区号换成宿主那句词，认不得的档位回空字（面板据此不画那一行）。
func mbArea(code int, o ModbusFcToolOptions) string {
	switch code {
	case mbAreaCoil:
		return o.Coils
	case mbAreaDiscrete:
		return o.Discrete
	case mbAreaInput:
		return o.InputRegs
	case mbAreaHolding:
		return o.HoldingRegs
	case mbAreaBoth:
		return o.BothRegs
	case mbAreaStatus:
		return o.Status
	}
	return ""
}

// ModbusFcToolOptions 是功能码那一件的说法位。
type ModbusFcToolOptions struct {
	// Code 是输入框的标题，Common 是那一排常用码的标题。
	Code, Common string
	// Decimal 是那格数的十进制写法（沿用 CRC 件已有的说法），Byte 是它落进帧里的那两位，
	// Name 是规范名，Area 是数据表区，Limit 是一次最多几个对象。
	Decimal, Byte, Name, Area, Limit string
	// 六个区名各一句：记法贴在词后面，所以整句要一起译（Coils (0x) 而不是把 0x 单拆）。
	Coils, Discrete, InputRegs, HoldingRegs, BothRegs, Status string
	// LimitText 含一个 %d，BothText 含两个（读写那一码的读个数与写个数不同）。
	LimitText, BothText string
	// Exception 是那一句「高位置着的码是异常响应」，只在码大于 127 时画。
	Exception string
	// Terms 换掉表里那些规范名，键就是库内那一份的原句；缺的档退回原文。
	Terms map[string]string
	// Copy 是每行末尾那颗钮的字，Bad 是「这格读不出一个字节」，
	// Undef 是「字节读得出来，但表里没有这一码」。
	Copy, Bad, Undef string
	// Hint 是那句「自定义段与厂商扩展」的交代，整句由宿主给，留空就不画。
	Hint string
}

// ModbusFcTool 把一个功能码读成它的名字、所在的数据表区与一次能带的对象数。
//
// code 归宿主，存的是那一个字节本身（0x83 也照原样存），因为人在查的是「帧里那个字节」，
// 把它先夹成 3 就看不见高位的含义了。四行读数全是现查的，一个字都不写回输入格。
func ModbusFcTool(label string, code *int, o ModbusFcToolOptions) ui.Element {
	if label == "" || code == nil {
		panic(fmt.Sprintf("tmaitools: ModbusFcTool %q needs a label and a bound pointer", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Code, "Function code")
	word(&o.Common, "Common")
	word(&o.Decimal, "Decimal")
	word(&o.Byte, "Byte")
	word(&o.Name, "Name")
	word(&o.Area, "Data area")
	word(&o.Limit, "Per request")
	word(&o.Coils, "Coils (0x)")
	word(&o.Discrete, "Discrete inputs (1x)")
	word(&o.InputRegs, "Input registers (3x)")
	word(&o.HoldingRegs, "Holding registers (4x)")
	word(&o.BothRegs, "Holding & input registers")
	word(&o.Status, "Exception status (2x)")
	word(&o.LimitText, "%d per request")
	word(&o.BothText, "%d read, %d written")
	word(&o.Exception, "the high bit is set, so this is the exception response of that code")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a byte (3, 03, 0x03)")
	word(&o.Undef, "no such function code in the standard")

	*code = mbBaseClamp(*code)
	host := kit.MirrorPtr(code)
	// 草稿字是本件自己的态：敲到「0x」还差后半截时不该把上一轮的名字冲掉。
	drawer := ui.NewSignal(strconv.Itoa(*code))
	// 亮着的那一颗也跟着码走，但它不回写宿主——镜像会把 0x83 夹成 0x03，
	// 而高位的含义正是这一件要多说那句的东西，所以它只是一面照出底下一码的镜子。
	pick := ui.NewSignal(mbBase(*code))
	bad := ui.NewSignal("")

	// 先问读不读得出字节，再问表里有没有这一码：「0x」那串半途时说的该是前者，
	// 而后者说的是这一码没定义，改的是号码不是写法。
	note := func() {
		txt := strings.TrimSpace(drawer.Peek())
		if txt == "" {
			bad.Set("")
			return
		}
		got, err := mbByte(txt)
		if err != nil {
			bad.Set(o.Bad)
			return
		}
		if mbRow(mbBase(got)) == nil {
			bad.Set(o.Undef)
			return
		}
		bad.Set("")
	}
	// 口径同晶振、结温那几件：认得出一个字节才写宿主，宿主在别处改了值才把规范形态回写框里。
	typeIn := func() {
		if got, err := mbByte(drawer.Peek()); err == nil {
			host.Set(got)
		}
		note()
	}
	ui.Watch(host.Get, func(v, _ int) {
		if got, err := mbByte(drawer.Peek()); err != nil || got != v {
			drawer.Set(strconv.Itoa(v))
		}
		pick.Set(mbBase(v))
		note()
	})

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Code, func() { fieldText(drawer, o.Code).OnChange(typeIn) })
			face(o.Common, func() {
				words := make([]string, 0, len(mbCommon))
				for _, n := range mbCommon {
					words = append(words, fmt.Sprintf("%02d", n))
				}
				picker("tmaitools-modbus-fc", words, mbCommon, pick, func(n int) { host.Set(n) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			ui.DynamicOn(host.Get, func(v int) {
				// 两行码永远画：填一个没定义的号时，「它是几」仍是人要抄走的东西，
				// 而表里没有名字可配的那句该由 badNote 说，不该把整块抹空。
				paneColumn(1, func() {
					readout(o.Decimal, func() string { return strconv.Itoa(v) }, o.Copy)
					readout(o.Byte, func() string { return fmt.Sprintf("0x%02X", v) }, o.Copy)
				})
				row := mbRow(mbBase(v))
				if row == nil {
					return
				}
				paneColumn(1, func() {
					wideReadout(o.Name, func() string { return mbTerm(o.Terms, row.Name) }, o.Copy)
					if area := mbArea(row.Area, o); area != "" {
						readout(o.Area, func() string { return area }, o.Copy)
					}
					switch {
					case row.MaxRead > 0:
						readout(o.Limit, func() string {
							return say(o.BothText, row.MaxRead, row.Max)
						}, o.Copy)
					case row.Max > 0:
						readout(o.Limit, func() string { return say(o.LimitText, row.Max) }, o.Copy)
					}
					// 那句说明跟着码走而不是跟着草稿走：填 0x83 时底下一码是 3，
					// 上面那三行讲的就是 3，这一行才补上「为什么名字对得上而码对不上」。
					if v >= 128 {
						kit.Muted(o.Exception).Style(s.Width(s.Fill), s.MaxLines(2),
							s.Ellipsis("…"), s.FontSize(t.Rem(0.72)))
					}
				})
			})
		})
	})
	return root
}

// mbBaseClamp 把宿主给的零值收成最常查的那一码（3），其余照原样。
//
// 退 3 而不是退 1：这十件对越界值一贯挑「一眼能看出面板在算什么」的那一档，
// 而 0x03 有名字、有区、有上限，三行读数开局就齐。零没有定义，越界照旧按没定义办。
func mbBaseClamp(code int) int {
	if code <= 0 || code > 255 {
		return 3
	}
	return code
}

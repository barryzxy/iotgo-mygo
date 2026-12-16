package tmaitools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件查的是 Modbus 的异常码：从站回了一帧高位置着的响应，第二个字节是几、
// 那一码说的是什么，以及现场通常为什么撞上它。
//
// 它与功能码那件是一对而不是一件事的两遍：那件吃一个字节、报它是哪一码；
// 这一件吃两个字节（失败的码与异常码），报的是回帧头两个字节怎么写。
// 只收规范里定义的那九个——07 与 09 是保留位，0c 起各家自己加（并发的与 LRC 的
// 那两个就在 40 与 65 附近），把它们编进表里就成了替厂商编规范。

// ModbusException 是异常码表里的一行：一码、它的规范名、现场通常为什么撞上它。
type ModbusException struct {
	Code  int
	Name  string
	Cause string
}

// ModbusExceptions 是那张表，顺序就是面板上那一排的次序。
//
// 名字与成因照规范那句话写短：前者是人要抄进文档的术语，后者是他要拿去比对现场的那一句。
// 0x05 那句容易读反——它不是「做完了」，而是「已经收下、还在做」，所以这一件把回帧
// 原样摆出来（与请求同码同号），那才是它真正长什么样。
func ModbusExceptions() []ModbusException {
	return []ModbusException{
		{Code: 1, Name: "Illegal Function", Cause: "this slave has no such function code"},
		{Code: 2, Name: "Illegal Data Address", Cause: "the address is outside the slave's table"},
		{Code: 3, Name: "Illegal Data Value", Cause: "that value is not allowed for the address"},
		{Code: 4, Name: "Server Device Failure", Cause: "the slave cannot process the request"},
		{Code: 5, Name: "Acknowledge", Cause: "a long operation started, no reply is ready"},
		{Code: 6, Name: "Slave Device Busy", Cause: "the slave is programming, send it again later"},
		{Code: 8, Name: "Memory Parity Error", Cause: "the programming memory failed its check"},
		{Code: 10, Name: "Gateway Path Unavailable", Cause: "the bridge on the way is not ready"},
		{Code: 11, Name: "Gateway Target No Response", Cause: "the remote slave did not answer"},
	}
}

// mbExCommon 是那一排钮上的六颗：串口链路上最常撞上的那几个。
//
// 0x08 之后三颗（内存校验与网关那两颗）不进那一排，一是宽度，二是它们本来就少；
// 冷僻的码由上面那格直接敲，与功能码那件同一分工。
var mbExCommon = []int{1, 2, 3, 4, 5, 6}

// mbExRow 按号找异常表里那一行，认不得的回 nil。
func mbExRow(code int) *ModbusException {
	for _, row := range ModbusExceptions() {
		if row.Code == code {
			got := row
			return &got
		}
	}
	return nil
}

// ModbusExToolOptions 是异常码那一件的说法位。
type ModbusExToolOptions struct {
	// FC 是「哪一码失败了」那格的标题，Ex 是异常码那格，Common 是那一排钮的标题。
	FC, Ex, Common string
	// Byte 是回帧里那个功能字节（0x83），Reply 是跟在从站地址后面的两个字节，
	// Name 是规范名，Cause 是那句成因。
	Byte, Reply, Name, Cause string
	// Echo 是那一句「0x05 的回帧与请求一模一样」，只在异常码是 5 时画。
	Echo string
	// Gateway 是那一句「这两码来自网关而不是从站」，只在 0x0a 与 0x0b 时画。
	Gateway string
	// Terms 换掉表里那些规范名与成因，键就是库内那一份的原句；缺的那句退回原文。
	Terms map[string]string
	// Copy 是每行末尾那颗钮的字，Bad 是「这格读不出一个字节」，
	// Undef 是「字节读得出来，但表里没有这一码」。
	Copy, Bad, Undef string
	// Hint 是那句「保留位与厂商扩展」的交代，整句由宿主给，留空就不画。
	Hint string
}

// ModbusExTool 由失败的码与异常码读出这一帧回的是什么、那一码通常为什么撞上。
//
// 两个指针都归宿主：码是从站回的那一个字节，异常码是它后面那一个，都不是这一件能替人定的。
// 四行读数全是现查的，一个字都不写回输入格——把人抓到的 0x0a 改成「合法值」是这一件
// 最不该做的事，那两个字节的组合本身就是要看的东西。
func ModbusExTool(label string, fc, ex *int, o ModbusExToolOptions) ui.Element {
	if label == "" || fc == nil || ex == nil {
		panic(fmt.Sprintf("tmaitools: ModbusExTool %q needs a label and two bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.FC, "Failed function code")
	word(&o.Ex, "Exception code")
	word(&o.Common, "Common")
	word(&o.Byte, "Byte")
	word(&o.Reply, "Reply bytes")
	word(&o.Name, "Name")
	word(&o.Cause, "Typical cause")
	word(&o.Echo, "an ACK comes back as the request itself, same code and same data")
	word(&o.Gateway, "these two come from the gateway, not from the slave behind it")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a byte (3, 03, 0x03)")
	word(&o.Undef, "no such exception code in the standard")

	*fc = mbBaseClamp(*fc)
	*ex = mbExClamp(*ex)
	funcs := kit.MirrorPtr(fc)
	code := kit.MirrorPtr(ex)
	// 两格草稿与功能码那件同一条口径：半途的那串字留在框里，认得出数才写宿主。
	cdraft := ui.NewSignal(strconv.Itoa(*fc))
	edraft := ui.NewSignal(strconv.Itoa(*ex))
	pick := ui.NewSignal(*ex)
	bad := ui.NewSignal("")

	// 两格谁动了都重问一次，但报的错只有一个：码填错了怪码，异常码填成 07 也一样的话，
	// 就永远指不到该改的那一格上。先问读不读得出字节，再问表里有没有这一码。
	note := func() {
		for _, txt := range []string{cdraft.Peek(), edraft.Peek()} {
			if strings.TrimSpace(txt) == "" {
				continue
			}
			if _, err := mbByte(txt); err != nil {
				bad.Set(o.Bad)
				return
			}
		}
		if mbExRow(code.Peek()) == nil {
			bad.Set(o.Undef)
			return
		}
		bad.Set("")
	}
	// 口径同晶振、结温那几件：认得出一个字节才写宿主，宿主在别处改了值才把规范形态回写框里。
	typeIn := func(draft *ui.Signal[string], host *ui.Signal[int]) func() {
		return func() {
			if got, err := mbByte(draft.Peek()); err == nil {
				host.Set(got)
			}
			note()
		}
	}
	hostIn := func(draft *ui.Signal[string], host *ui.Signal[int]) func(int, int) {
		return func(v, _ int) {
			if got, err := mbByte(draft.Peek()); err != nil || got != v {
				draft.Set(strconv.Itoa(v))
			}
			note()
		}
	}
	ui.Watch(funcs.Get, hostIn(cdraft, funcs))
	ui.Watch(code.Get, func(v, _ int) {
		pick.Set(v)
		hostIn(edraft, code)(v, v)
	})

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.FC, func() { fieldText(cdraft, o.FC).OnChange(typeIn(cdraft, funcs)) })
			face(o.Ex, func() { fieldText(edraft, o.Ex).OnChange(typeIn(edraft, code)) })
			face(o.Common, func() {
				words := make([]string, 0, len(mbExCommon))
				for _, n := range mbExCommon {
					words = append(words, fmt.Sprintf("%02d", n))
				}
				picker("tmaitools-modbus-ex", words, mbExCommon, pick, func(n int) { code.Set(n) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 两格一起现算：只问一格的话，码从 03 换成 10 时那四行会停在上一帧上。
			ui.DynamicOn(func() mbExRead { return mbExOf(funcs.Get(), code.Get(), o) },
				func(got mbExRead) {
					if !got.ok {
						return
					}
					paneColumn(1, func() {
						readout(o.Byte, func() string { return got.head }, o.Copy)
						readout(o.Reply, func() string { return got.reply }, o.Copy)
						wideReadout(o.Name, func() string { return got.name }, o.Copy)
						wideReadout(o.Cause, func() string { return got.cause }, o.Copy)
						// 两句说明各跟一码：0x05 那条要说的是「别把回帧当成功」，
						// 网关那两条要说的是「报错的不是从站」——都改得动人下一步做什么。
						if got.note != "" {
							kit.Muted(got.note).Style(s.Width(s.Fill), s.MaxLines(2),
								s.Ellipsis("…"), s.FontSize(t.Rem(0.72)))
						}
					})
				})
		})
	})
	return root
}

// mbExRead 是面板要画的那四行与那一句说明，一次算完：
// 分开各问一格会出现「回帧按新的码、名字按旧的码」那种自相矛盾。
type mbExRead struct {
	head, reply, name, cause, note string
	ok                             bool
}

// mbExOf 由两个字节摊出那几行。异常码不在表里就整个不算——
// 只报得出回帧首字节的面板不如不报，那一格该说的话是「这一码没定义」。
func mbExOf(fc, ex int, o ModbusExToolOptions) mbExRead {
	row := mbExRow(ex)
	if row == nil {
		return mbExRead{}
	}
	got := mbExRead{
		head:  fmt.Sprintf("0x%02X", fc|0x80),
		reply: hexAll([]byte{byte(fc | 0x80), byte(ex)}),
		name:  mbTerm(o.Terms, row.Name),
		cause: mbTerm(o.Terms, row.Cause),
		ok:    true,
	}
	switch {
	case ex == 5:
		got.note = o.Echo
	case ex >= 10:
		got.note = o.Gateway
	}
	return got
}

// mbExClamp 把宿主给的零值收成最常撞上的那一码（0x02），越界的照原样留给报错去说。
//
// 与功能码那件退 3 同一条理由：开局要有名字，空着的面板看不出这一件在算什么。
func mbExClamp(code int) int {
	if code <= 0 {
		return 2
	}
	return code
}

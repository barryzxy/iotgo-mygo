package tmaitools

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// bcdDigits 把压缩 BCD 的字节读成十进制串，每字节两位、高半字节在前。
//
// 高在前是这一族的通行写法——RTC 的时分秒、老式仪表的读数帧都按「0x23 读作 23」排。
// 低在前的那一种（AT 命令里偶尔见）是另一套约定，本件不替人猜：猜错的读数看着完全正常，
// 只在换电池那天对不上账。
//
// 半字节大于 9 就报错并把是第几个字节说出来：0x9A 硬读成 "910" 是最难查的一类错，
// 它不像乱码那样刺眼，长得像一个数。报错时前半段照样交回，与 parseHexBytes 同一条口径。
func bcdDigits(bs []byte) (string, error) {
	var b strings.Builder
	b.Grow(len(bs) * 2)
	for i, x := range bs {
		hi, lo := x>>4, x&0x0f
		if hi > 9 || lo > 9 {
			return b.String(), fmt.Errorf("tmaitools: byte %d is %02X, not packed BCD", i, x)
		}
		b.WriteByte('0' + hi)
		b.WriteByte('0' + lo)
	}
	return b.String(), nil
}

// bcdBytes 把一串十进制数字编成压缩 BCD，奇数位在最左边补一个 0。
//
// 补左而不是补右：人手写 BCD 时「9」说的是 0x09，往右补就成了 0x90，一位数挪一个量级。
// 补上的那位会在 Digits 那行读数里露出来，所以这不是偷偷改用户的输入，是把约定摊开给他看。
// 空格一类分隔照旧剥掉——粘自己刚读到的那一行回来才不该报错。
func bcdBytes(digits string) ([]byte, error) {
	t := strings.Join(strings.Fields(digits), "")
	if t == "" {
		return nil, nil
	}
	for i := 0; i < len(t); i++ {
		if t[i] < '0' || t[i] > '9' {
			return nil, fmt.Errorf("tmaitools: %q is not a decimal digit", t[i])
		}
	}
	if len(t)%2 != 0 {
		t = "0" + t
	}
	out := make([]byte, len(t)/2)
	for i := range out {
		out[i] = byte((t[2*i]-'0')<<4 | (t[2*i+1] - '0'))
	}
	return out, nil
}

// bcdModes 是那两颗方向钮：0 把 BCD 读成十进制，1 把十进制编成 BCD。
const (
	bcdDecode = iota
	bcdEncode
)

// bcdModeClamp 把宿主给的方向收成两档之一，越界退「读成十进制」——
// 那是这一件最初的本事，也是零值该说的那句话。
func bcdModeClamp(m int) int {
	if m != bcdEncode {
		return bcdDecode
	}
	return bcdEncode
}

// BCDToolOptions 是压缩 BCD 那件的说法位。
type BCDToolOptions struct {
	// Input 是解码方向上输入框的标题（那一格吃的是 hex），Numbers 是编码方向上替掉它的
	// 标题（那一格吃的是十进制数字）。Mode 是方向那一排的名字，Decode/Encode 是两颗钮的脸。
	Input, Numbers, Mode, Decode, Encode string
	// Digits 是十进制那一行读数的标签，Bytes 是十六进制那一行的。
	Digits, Bytes string
	// Copy 是每行末尾那颗钮的字。三句报错各指一处：Bad 是「这串抠不出字节」，
	// Illegal 是「抠得出字节但里面有半字节大于 9」，NotDigits 是编码方向上
	// 「这串不是十进制数字」。前两条在网页参考实现里就是分开的两句，混成一句
	// 会让人去查错的那一头。
	Copy, Bad, Illegal, NotDigits string
	// Hint 是那句「每字节两位、高半字节在前」的交代：整句由宿主给，留空就不画。
	Hint string
}

// BCDTool 在压缩 BCD 的字节与十进制串之间来回。
//
// text 归宿主，存的是当前方向上那一份输入（读档存 hex，编档存数字）；两行读数都是现算的，
// 不落回宿主——把人刚贴进来的帧改掉是工具最不该做的事。两行读数在两个方向上都摆着，
// 因为「编完再解回来看看」本来就是这个工具的日常，省一次点击。
func BCDTool(label string, text *string, mode *int, o BCDToolOptions) ui.Element {
	if label == "" || text == nil || mode == nil {
		panic(fmt.Sprintf("tmaitools: BCDTool %q needs a label and two bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Input, "Hex")
	word(&o.Numbers, "Decimal")
	word(&o.Mode, "Direction")
	word(&o.Decode, "BCD → decimal")
	word(&o.Encode, "decimal → BCD")
	word(&o.Digits, "Digits")
	word(&o.Bytes, "Bytes")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a hex byte string")
	word(&o.Illegal, "a BCD digit is above 9")
	word(&o.NotDigits, "only decimal digits here")

	*mode = bcdModeClamp(*mode)
	src := kit.MirrorPtr(text)
	sel := kit.MirrorPtr(mode)
	bad := ui.NewSignal("")
	// 报错只在事件里写：绘制轮里 Set 会把这一页拖成一边画一边改状态。
	// 换方向也要重算一次——同一串字在两个方向上一边合法一边不合法。
	ui.Watch(src.Get, func(v, _ string) { bad.Set(bcdComplain(v, sel.Peek(), o)) })
	ui.Watch(sel.Get, func(m, _ int) { bad.Set(bcdComplain(src.Peek(), m, o)) })

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			// 输入格吃什么字随方向变，标题就得跟着换：对着一个写着 Hex 的框敲 1234，
			// 人会先怀疑自己打错了而不是怀疑标题。整格重装而不是只换字，因为 face
			// 的标题是画进去的定值。
			ui.DynamicOn(sel.Get, func(m int) {
				caption := o.Input
				if bcdModeClamp(m) == bcdEncode {
					caption = o.Numbers
				}
				face(caption, func() { fieldText(src, caption) })
			})
			face(o.Mode, func() {
				picker("tmaitools-bcd-mode", []string{o.Decode, o.Encode},
					[]int{bcdDecode, bcdEncode}, sel, func(m int) { sel.Set(m) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 两行都从 bcdPair 来：一次点击会重画两行，各算一遍就等于把同一条
			// 规则抄在两处，将来其中一处改了，屏上就会出现「这行说它合法那行说它不合法」。
			// 整对儿一起进出，而不是留着两行空值：一行「Digits」后面跟着空白，
			// 读的人分不清是工具没算还是这串本来就没错；而 CopyButton 吃的是绑定，
			// 点一下就往剪贴板写个空串，把人家刚抄走的东西悄悄抹了。
			// 方向在这里必须 Get：换档要重画这两行，Peek 不订阅，屏上会停在上一档的读数。
			ui.Show(func() bool { digits, _ := bcdPair(src.Get(), sel.Get()); return digits != "" }, func() {
				readout(o.Digits, func() string { digits, _ := bcdPair(src.Get(), sel.Get()); return digits }, o.Copy)
				readout(o.Bytes, func() string { _, bytes := bcdPair(src.Get(), sel.Get()); return bytes }, o.Copy)
			})
		})
	})
	return root
}

// bcdPair 按当前方向把两行读数一起算出来，算不出来就两格一起回空串。
//
// 读档：先抠字节再读数字，任一环节失败两行都空着——半截的 hex 摆在一句「这不是 BCD」
// 旁边只会让人以为工具自己没算完。编档相反，那一位补出来的 0 一定要在 Digits 上露出来，
// 因为它是本件替用户做掉的唯一一次改写。
func bcdPair(text string, mode int) (digits, bytes string) {
	if bcdModeClamp(mode) == bcdEncode {
		out, err := bcdBytes(text)
		if err != nil {
			return "", ""
		}
		if len(out) == 0 {
			return "", ""
		}
		digits, _ = bcdDigits(out)
		return digits, hexAll(out)
	}
	bs, err := parseHexBytes(text)
	if err != nil || len(bs) == 0 {
		return "", ""
	}
	got, err := bcdDigits(bs)
	if err != nil {
		return "", ""
	}
	return got, hexAll(bs)
}

// bcdComplain 按当前方向试算一遍，把「算不出来」换成宿主给的那句话。
//
// 空串是说这串输入没问题——空输入也算没问题：那只是一格还没打字，不是错，
// 给一格空输入挂红字会让人以为工具坏了。
func bcdComplain(text string, mode int, o BCDToolOptions) string {
	if bcdModeClamp(mode) == bcdEncode {
		if _, err := bcdBytes(text); err != nil {
			return o.NotDigits
		}
		return ""
	}
	bs, err := parseHexBytes(text)
	if err != nil {
		return o.Bad
	}
	if _, err := bcdDigits(bs); err != nil {
		return o.Illegal
	}
	return ""
}

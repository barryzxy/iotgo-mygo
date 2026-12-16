package tmaitools

import (
	"fmt"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// pctKeep 说这个字节在百分号编码里能不能原样留着。
//
// 两档口径分别对着 JavaScript 的两个函数：组件档（encodeURIComponent）留下
// 字母数字与 -_.~!*'() 这九个字，整串档（encodeURI）再多留 ;/:@&=+$,#。
// 后者假定你交给它本来就是一串结构完整的 URL，把它的骨架字符抹成 %3A
// 就把地址毁了。
//
// 按字节判而不是按 rune：非 ASCII 一律不进这个集合，交给 UTF-8 的三颗 %XX。
func pctKeep(b byte, whole bool) bool {
	switch {
	case b >= '0' && b <= '9', b >= 'a' && b <= 'z', b >= 'A' && b <= 'Z':
		return true
	case b == '-' || b == '_' || b == '.' || b == '~':
		return true
	case b == '!' || b == '*' || b == '\'' || b == '(' || b == ')':
		return true
	case whole && (b == ';' || b == '/' || b == '?' || b == ':' || b == '@' ||
		b == '&' || b == '=' || b == '+' || b == '$' || b == ',' || b == '#'):
		return true
	}
	return false
}

// pctEncode 把一段字百分号编码：非保留字节先编成 UTF-8（这里已经是字节串，所以
// 直接逐字节），每个不留下的字节写成 %XX 大写。
//
// 空格写成 %20 而不是 +：+ 是表单那套（application/x-www-form-urlencoded）的私有写法，
// 放进查询串的一个值里对，放进路径里就错——本件不猜宿主在编哪一段，所以只用两档里
// 都成立的那一种。
func pctEncode(text string, whole bool) string {
	var out []byte
	for i := 0; i < len(text); i++ {
		b := text[i]
		if pctKeep(b, whole) {
			out = append(out, b)
			continue
		}
		out = append(out, fmt.Sprintf("%%%02X", b)...)
	}
	return string(out)
}

// pctDecode 严格解百分号编码：'%' 后面必须跟着两位十六进制，否则报错并把已解出的
// 前半交回——与 parseHexBytes 同一条口径，边打字边看的人要的是「前面这些还对」。
//
// 解出来的字节还得是一段合法的 UTF-8，否则「%C3」这种截断只会在屏上留一个替换字符，
// 而那一格看着像解成功了。'+' 原样留着：它是不是空格取决于这段字从哪儿来，本件不知道。
func pctDecode(text string) (string, error) {
	var out []byte
	for i := 0; i < len(text); i++ {
		if text[i] != '%' {
			out = append(out, text[i])
			continue
		}
		if i+2 >= len(text) || hexVal(rune(text[i+1])) < 0 || hexVal(rune(text[i+2])) < 0 {
			end := i + 3
			if end > len(text) {
				end = len(text)
			}
			return string(out), fmt.Errorf("tmaitools: %q is not a percent escape", text[i:end])
		}
		out = append(out, byte(hexVal(rune(text[i+1]))<<4|hexVal(rune(text[i+2]))))
		i += 2
	}
	if !utf8.Valid(out) {
		return string(out), fmt.Errorf("tmaitools: %q is not UTF-8 once unescaped", string(out))
	}
	return string(out), nil
}

// urlEncode 与 urlDecode 是那两颗方向钮的下标：0 编，1 解。
const (
	urlEncode = iota
	urlDecode
)

// URLToolOptions 是 URL 件的说法位。
type URLToolOptions struct {
	// Input 是输入框的标题，Mode 是方向那一排的标题，Encode/Decode 是那颗钮的字。
	Input, Mode, Encode, Decode string
	// Component 是「按一段值编」那行读数的标签，Whole 是「按整串 URL 编」那行，
	// Decoded 是解码那一行的标签。
	Component, Whole, Decoded string
	// Copy 是每行末尾那颗钮的字，Bad 是「这串解不开」。
	Copy, Bad string
	// Hint 是那句「空格写成 %20、表单里才写 +」的说明：整句话由宿主给，留空就不画。
	Hint string
}

// URLTool 把一段字做百分号编码，或把它解回来。
//
// text 归宿主，存的是没编码也没解码的那一份原话；屏上的行都是现算的读数，不落回宿主
// ——一键写回会把人刚敲的 URL 改掉，而「编完想拿回去改原话」是常事。
// 编的时候两档同时摆出来（值 / 整串），因为分不清手里那串是哪一个的人是真会算错的；
// 解只有一种解法，所以解档只留一行。方向绑一个下标，与 CRC 的档位同一条口径。
func URLTool(label string, text *string, mode *int, o URLToolOptions) ui.Element {
	if label == "" || text == nil || mode == nil {
		panic(fmt.Sprintf("tmaitools: URLTool %q needs a label and two bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Input, "Text")
	word(&o.Mode, "Direction")
	word(&o.Encode, "Encode")
	word(&o.Decode, "Decode")
	word(&o.Component, "Query value")
	word(&o.Whole, "Whole URL")
	word(&o.Decoded, "Decoded")
	word(&o.Copy, "Copy")
	word(&o.Bad, "a % must be followed by two hex digits")

	*mode = urlModeClamp(*mode)
	src := kit.MirrorPtr(text)
	sel := kit.MirrorPtr(mode)
	bad := ui.NewSignal("")
	// 报错只在事件里写：绘制轮里 Set 会把这一页拖成一边画一边改状态。
	// 编码那一档不存在解不开的字，所以这句提示只在解档那一块里摆。
	ui.Watch(src.Get, func(v, _ string) {
		if _, err := pctDecode(v); err != nil {
			bad.Set(o.Bad)
			return
		}
		bad.Set("")
	})

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Input, func() { fieldText(src, o.Input) })
			face(o.Mode, func() {
				picker("tmaitools-url-mode", []string{o.Encode, o.Decode},
					[]int{urlEncode, urlDecode}, sel, func(m int) { sel.Set(m) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			// 两档还是那一行、要不要那句报错，都随方向换：行数变了就整块重装，
			// 留着旧的会让人对着一行「Query value」读数不知在看什么。
			ui.DynamicOn(sel.Get, func(m int) {
				ui.Column().Key("tmaitools-url-body").
					Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
					if urlModeClamp(m) == urlDecode {
						badNote(bad)
						readout(o.Decoded, func() string { out, _ := pctDecode(src.Get()); return out }, o.Copy)
						return
					}
					readout(o.Component, func() string { return pctEncode(src.Get(), false) }, o.Copy)
					readout(o.Whole, func() string { return pctEncode(src.Get(), true) }, o.Copy)
				})
			})
		})
	})
	return root
}

// urlModeClamp 把宿主给的方向收成两档之一：越界退「编」，
// 与各件对越界值的宽容同一条口径。
func urlModeClamp(m int) int {
	if m != urlDecode {
		return urlEncode
	}
	return urlDecode
}

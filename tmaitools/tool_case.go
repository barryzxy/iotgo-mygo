package tmaitools

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// swapCase 把每个字母翻到另一头，没有大小写的字（数字、汉字、标点）原样留着。
//
// 逐 rune 而不是逐字节：ToUpper/ToLower 认得整张 Unicode 表，「á」要翻成「Á」而不是
// 被当成非字母跳过。先判 IsUpper 再判 IsLower、两都不占就留原样，而不是无条件 ToUpper
// 再比大小写——有几个字符（如「ǅ」）翻一次会跳到第三种形态上，翻不动时宁可留原字。
func swapCase(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	for _, r := range text {
		switch {
		case unicode.IsUpper(r):
			b.WriteRune(unicode.ToLower(r))
		case unicode.IsLower(r):
			b.WriteRune(unicode.ToUpper(r))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// titleCase 把每个词的首字母大写、词内其余字母小写。
//
// 连其余字母一起小写才对：人要把它从「HELLO WORLD」捞回「Hello World」，只翻首字母
// 会留下一串「HELLO wORLD」。词的边界取「前一个不是字母也不是数字」，撇号算词内——
// 否则「world's」会被切成「World'S」，而那不是一个词。
func titleCase(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	joined := false
	for _, r := range text {
		switch {
		case !joined && unicode.IsLetter(r):
			b.WriteRune(unicode.ToUpper(r))
		case joined && unicode.IsLetter(r):
			b.WriteRune(unicode.ToLower(r))
		default:
			b.WriteRune(r)
		}
		joined = unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' || r == '’'
	}
	return b.String()
}

// sentenceCase 把每句的首字母大写，其余小写。
//
// 句界的判据是「句末标点后面真的跟着空白或到此为止」：光看标点会把 "e.g. foo" 拆成
// "E.G. Foo"，那是把缩写当成了两句话。一句以数字或标点开头时也算起了头（"1. hello"
// 仍然要把 h 抬起来），但标点本身不重开一句，免得省略号「…」连着三颗各开一句。
func sentenceCase(text string) string {
	rs := []rune(strings.ToLower(text))
	open := true
	for i, r := range rs {
		switch {
		case open && unicode.IsLetter(r):
			rs[i] = unicode.ToUpper(r)
			open = false
		case open && !unicode.IsSpace(r):
			open = false
		case r == '.' || r == '!' || r == '?' || r == '。' || r == '！' || r == '？':
			open = i+1 == len(rs) || unicode.IsSpace(rs[i+1])
		}
	}
	return string(rs)
}

// CaseToolOptions 是大小写那一件的说法位。
type CaseToolOptions struct {
	// Input 是输入框的标题；五个标签是五行读数的标签，同时也是那一种写法的名字。
	Input, Upper, Lower, Swap, Title, Sentence string
	// Copy 是每行末尾那颗钮的字。
	Copy string
}

// CaseTool 把一段字同时摆成全大写、全小写、大小写互换、标题与句首五种写法。
//
// text 归宿主，存的是没动过的那一份原话；五行都是现算的读数，没有一行写回宿主——
// 「转完还想拿原话再转一档」是常态，把转换结果盖回输入框就等于让人重写。五档并排而不是
// 给一颗按钮循环换：这五种写法之间没有先后，看见全部才挑得出要哪一个，而它们各自无损。
//
// 汉字、数字与标点在这五档下原样不动，所以这一件对中文草稿只会给出「五个一样的读数」，
// 那是对的结果而不是坏掉的面板。
func CaseTool(label string, text *string, o CaseToolOptions) ui.Element {
	if label == "" || text == nil {
		panic(fmt.Sprintf("tmaitools: CaseTool %q needs a label and a bound text", label))
	}
	word(&o.Input, "Text")
	word(&o.Upper, "UPPER")
	word(&o.Lower, "lower")
	word(&o.Swap, "Swap")
	word(&o.Title, "Title")
	word(&o.Sentence, "Sentence")
	word(&o.Copy, "Copy")

	src := kit.MirrorPtr(text)
	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Input, func() { fieldText(src, o.Input) })
			// 五种写法都是整句话，截断了就等于没读：走 wideReadout 而不是 readout。
			wideReadout(o.Upper, func() string { return strings.ToUpper(src.Get()) }, o.Copy)
			wideReadout(o.Lower, func() string { return strings.ToLower(src.Get()) }, o.Copy)
			wideReadout(o.Swap, func() string { return swapCase(src.Get()) }, o.Copy)
			wideReadout(o.Title, func() string { return titleCase(src.Get()) }, o.Copy)
			wideReadout(o.Sentence, func() string { return sentenceCase(src.Get()) }, o.Copy)
		})
	})
	return root
}

package typography

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DiffText shows deleted and inserted text with changing fades.
//
// 两段文字各收一个 ui.StringValue 而不是 string：1.0 的视图只装配一轮，传死字符串就等于
// 把第一次的值钉住，ContentTransition 再无内容可补。分成两个类型参数是为了让
// 「一段是信号、一段是字面量」的调用点也能推断出来，老调用点传两个字面量照样编译。
func DiffText[D, I ui.StringValue](deleted D, inserted I) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Children(func() {
		ui.Text(deleted).Style(s.MinWidth(1), s.MinHeight(t.FontSize), s.TextColor(s.Palette.Danger), s.Strikethrough(true)).
			ContentTransition(ui.ContentTransition{})
		ui.Text(inserted).Style(s.MinWidth(1), s.MinHeight(t.FontSize), s.TextColor(s.Palette.Success)).
			ContentTransition(ui.ContentTransition{})
	})
}

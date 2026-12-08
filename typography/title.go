package typography

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Title is bold text whose changes cross-fade.
//
// 收 ui.StringValue 而不是 string：视图只装配一轮，传死字符串就把第一次的值钉住了，
// 注释里那句「changes cross-fade」也就无从发生。
func Title[V ui.StringValue](text V) ui.Element {
	c := ui.Current()
	return ui.Text(text).Style(s.FontWeight(s.Bold), s.FontSize(ui.Untrack(c.Theme).Rem(1.25))).ContentTransition(ui.ContentTransition{})
}

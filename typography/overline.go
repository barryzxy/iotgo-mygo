package typography

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Overline is an uppercase spaced label with cross-fading changes.
//
// 大写这一步绕不过去：ui.StringValue 是并集约束，不能直接喂给 strings.ToUpper，
// 所以用 kit.Read 收成取值函数再交给 ui.Text——转的是值的路子，不是把信号拍成一次性的字符串。
func Overline[V ui.StringValue](text V) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Text(func() string { return strings.ToUpper(kit.Read(text)()) }).
		Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.75)), s.LetterSpacing(t.Rem(0.08))).
		ContentTransition(ui.ContentTransition{})
}

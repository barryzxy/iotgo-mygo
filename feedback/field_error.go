package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FieldError is error text that shakes in; empty shows nothing.
//
// message 是个定死的字符串，视图又只装配一轮，所以老代码里「文案换了就重摇一次」
// 的那个计数再也不会第二次变动：删掉它，留下挂载这一次抖动，就是这一版能做的事。
func FieldError(message string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill))
	return root.Children(func() {
		if message == "" {
			return
		}
		row := ui.Row().Style(s.Gap(t.Space(1.5)), s.TextColor(s.Palette.Danger)).Role(ui.RoleStatus).Label(message).Key("error")
		kit.Arrive(row, s.Transform{}, 0).Style(collapse)
		shakeAnim := ui.Keyframes(shake)
		row.Style(s.X(func() float32 { return shakeAnim.Get() })).Children(func() {
			ui.Icon(icon.Must("circle-alert")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(message).Style(s.FontSize(t.Rem(0.85)))
		})
	})
}

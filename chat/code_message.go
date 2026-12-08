package chat

import (
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CodeMessageOptions name the copy button.
type CodeMessageOptions struct {
	Copy string
}

// CodeMessage is a code block bubble with copy.
func CodeMessage(lang, code string, o CodeMessageOptions) (root, copy ui.Element) {
	c := ui.Current()
	if code == "" {
		panic("chat: CodeMessage needs code")
	}
	def(&o.Copy, "Copy")
	t := c.Theme()
	root = ui.Column().Style(s.AlignSelf(s.Start), s.MaxWidth(t.Space(100)), s.Gap(t.Space(1)), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius*2), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Role(ui.RoleGroup).Label(lang)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			kit.Muted(lang).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true))
			copy = button.CopyButton(o.Copy, code)
		})
		ui.Text(code).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)))
	})
	copy.OnClick(func() {
		kit.Log("CodeMessage", "copied", "runes", utf8.RuneCountInString(code))
	})
	return root, copy
}

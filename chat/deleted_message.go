package chat

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeletedMessageOptions tune a DeletedMessage.
type DeletedMessageOptions struct {
	Text string
}

// DeletedMessage is a "Message deleted" placeholder; fades in.
func DeletedMessage(o DeletedMessageOptions) ui.Element {
	c := ui.Current()
	def(&o.Text, "Message deleted")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius*2), s.TextColor(s.Palette.
		TextMuted)).Role(ui.RoleStatus).Label(o.Text)
	root.Draw(kit.Inside(t.Radius*2, func(p *ui.Painter, r ui.Rect) { p.StrokeDashed(r, s.Palette.Border, t.Radius*2, 1) }))
	kit.Arrive(root, s.Transform{}, 0)
	return root.Children(func() {
		ui.Icon(icon.Must("ban")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		ui.Text(o.Text).Style(s.Italic(true), s.FontSize(t.Rem(0.9)))
	})
}

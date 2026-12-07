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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius*2), s.TextColor(s.Palette.
		TextMuted)).Role(ui.RoleStatus).Label(o.Text)
	root.Draw(kit.Inside(t.Radius*2, func(p *ui.Painter, r ui.Rect) { p.StrokeDashed(r, s.Palette.Border, t.Radius*2, 1) }))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{}, 0)
	return root.Children(func() {
		ui.Icon(icon.Must("ban")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Text).Style(s.Italic(true), s.FontSize(t.Rem(0.9)))
	})
}

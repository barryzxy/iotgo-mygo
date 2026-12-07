package chat

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SystemMessage is a centered muted event line.
func SystemMessage(text string) ui.Element {
	c := ui.Current()
	if text == "" {
		panic("chat: SystemMessage needs text")
	}
	t := c.Theme()
	root := ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Role(ui.RoleStatus)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{}, 0)
	return root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(text).Style(s.FontSize(t.Rem(0.8)), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.Surface))
	})
}

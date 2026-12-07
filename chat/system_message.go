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
		kit.Muted(text).FontSize(t.Rem(0.8)).Padding(t.Space(0.5), t.Space(2)).Radius(999).Background(s.Palette.Surface)
	})
}

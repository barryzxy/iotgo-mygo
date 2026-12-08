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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Role(ui.RoleStatus)
	kit.Arrive(root, s.Transform{}, 0)
	return root.Children(func() {
		kit.Muted(text).Style(s.FontSize(t.Rem(0.8)), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.Surface))
	})
}

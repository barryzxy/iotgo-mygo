package chat

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Turn lays one utterance out apart from its surface, such as a Bubble.
// Outgoing turns sit on the trailing edge; incoming ones take the room they
// are given. Message names the data these turns are built from.
func Turn(outgoing bool, content func(*ui.Context)) ui.Element {
	c := ui.Current()
	t := c.Theme()
	e := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(t.Space(1)))
	if outgoing {
		e.Style(s.Align(s.End))
	}
	return e.Children(func() {
		if content != nil {
			content()
		}
	})
}

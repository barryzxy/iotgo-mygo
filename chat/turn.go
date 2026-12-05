package chat

import (
	"github.com/egoist/mygo/ui"
)

// Turn lays one utterance out apart from its surface, such as a Bubble.
// Outgoing turns sit on the trailing edge; incoming ones take the room they
// are given. Message names the data these turns are built from.
func Turn(c *ui.Context, outgoing bool, content func(*ui.Context)) ui.Element {
	t := c.Theme()
	e := ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Gap(t.Space(1))
	if outgoing {
		e.AlignItems(ui.End)
	}
	return e.Children(func() {
		if content != nil {
			content(c)
		}
	})
}

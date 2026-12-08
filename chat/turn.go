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
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	e := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(t.Space(1)))
	if outgoing {
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
		e.Style(s.Align(s.End))
	}
	return e.Children(func() {
		if content != nil {
			content()
		}
	})
}

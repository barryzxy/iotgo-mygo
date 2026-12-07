package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Caret is a blinking text caret one line tall.
func Caret() ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Radius(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	e := ui.Box().Style(s.Width(t.Space(0.5)), s.Height(t.Rem(1.25))).Style(s.NoShrink(true), s.Radius(t.Space(0.25)), s.Background(s.Palette.Accent))
	// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
	return e.Style(ui.LiveOpacity(unit(phase(e, 1060*time.Millisecond) < 0.55)))
}

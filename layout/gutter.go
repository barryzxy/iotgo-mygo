package layout

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Gutter reserves n theme units; size changes transition.
)

func Gutter(n float32) ui.Element {
	c := ui.Current()
	if !finite(n) || n < 0 {
		panic("layout: Gutter n must be finite and non-negative")
	}
	// TODO(mygo 1.0): .Basis(c.Theme().Space(n)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Style(s.Basis(c.Theme().Space(n)), s.NoShrink(true), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true}))
}

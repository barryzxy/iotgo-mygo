package layout

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stack is a column gapped in theme units; size animates.
func Stack(gap float32, content func()) ui.Element {
	c := ui.Current()
	if !finite(gap) || gap < 0 {
		panic("layout: Stack gap must be finite and non-negative")
	}
	// TODO(mygo 1.0): .Gap(c.Theme().Space(gap)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(s.Gap(c.Theme().Space(gap)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true})).Children(content)
}

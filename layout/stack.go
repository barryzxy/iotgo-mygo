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
	return ui.Column().Style(s.Gap(ui.Untrack(c.Theme).Space(gap)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true})).Children(content)
}

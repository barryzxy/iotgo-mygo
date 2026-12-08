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
	return ui.Box().Style(s.Basis(ui.Untrack(c.Theme).Space(n)), s.NoShrink(true), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true}))
}

package layout

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Inline is a wrapping row in theme gaps; size animates.
func Inline(gap float32, content func()) ui.Element {
	c := ui.Current()
	if !finite(gap) || gap < 0 {
		panic("layout: Inline gap must be finite and non-negative")
	}
	return ui.Row().Style(s.Wrap(true), s.Gap(ui.Untrack(c.Theme).Space(gap)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true})).Children(content)
}

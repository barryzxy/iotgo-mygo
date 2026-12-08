package layout

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AutoGrid fits as many columns as minWidth allows.
func AutoGrid(minWidth float32, items []func()) ui.Element {
	c := ui.Current()
	if !finite(minWidth) || minWidth <= 0 {
		panic("layout: AutoGrid minWidth must be finite and positive")
	}
	gap := ui.Untrack(c.Theme).Space(3)
	root := ui.Box().Style(s.Width(s.Fill), s.Gap(gap))
	w := ui.NewSignal(root.LayoutBounds().W)
	// Settle compares a measurement against the last one it saw as the element
	// paints: both sides are read once on purpose, since a Draw follows
	// nothing and the column count below is what does the following.
	kit.Settle(root, []float32{w.Peek()}, func() []float32 {
		w.Set(root.LayoutBounds().W)
		return []float32{w.Peek()}
	})
	return root.Style(s.Columns(func() style.TrackList {
		width := w.Get()
		n := max(1, int((width+gap)/(minWidth+gap)))
		return s.Repeat(n, s.Fr(1))
	})).Children(func() {
		for i, it := range items {
			ui.Box().Key(i).Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true, Size: true})).Children(it)
		}
	})
}

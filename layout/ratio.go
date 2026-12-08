package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Ratio splits a row's width by weights; weights spring.
)

func Ratio(weights []float32, items []func()) ui.Element {
	c := ui.Current()
	if len(weights) == 0 || len(weights) != len(items) {
		panic("layout: Ratio needs one weight per item")
	}
	sum := float32(0)
	for _, w := range weights {
		if !finite(w) || w < 0 {
			panic("layout: Ratio weights must be finite and non-negative")
		}
		sum += w
	}
	if sum == 0 {
		panic("layout: Ratio weights sum to zero")
	}
	return ui.Row().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(3)), s.Align(s.Stretch)).Children(func() {
		for i, it := range items {
			b := ui.Column().Key(i).Style(s.Basis(0), s.Overflow(s.ClipX))
			// The weights come in as a plain slice, so a different share means
			// this row was built again: a tween of a value the element is
			// never told differently about would wait on a change that cannot
			// come.
			b.Style(s.Grow(weights[i])).Children(it)
		}
	})
}

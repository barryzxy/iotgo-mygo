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
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)), s.Align(s.Stretch)).Children(func() {
		for i, it := range items {
			b := ui.Column().Key(i).Style(s.Basis(0), s.Overflow(s.ClipX))
			// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			grow := ui.AnimateTo(func() float32 { return weights[i] }, ui.Snappy)
			b.Style(s.Grow(func() float32 { return grow.Get() })).Children(it)
		}
	})
}

package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Float offsets content over its parent; offset springs.
)

func Float(x, y float32, content func()) ui.Element {
	if !finite(x) || !finite(y) {
		panic("layout: Float offset must be finite")
	}
	b := ui.Box().Style(s.Position(s.Absolute))
	// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	return b.Style(s.Left(ui.AnimateTo(func() float32 { return x }, ui.Snappy).Get)).Style(s.Top(ui.AnimateTo(func() float32 { return y }, ui.Snappy).Get)).Children(content)
}

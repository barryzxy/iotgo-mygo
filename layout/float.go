package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Float offsets content over its parent; offset springs.
)

func Float(x, y func() float32, content func()) ui.Element {
	if x == nil || y == nil {
		panic("layout: Float offset must be finite")
	}
	b := ui.Box().Style(s.Position(s.Absolute))
	// An offset is checked where it is read, which is the frame the app hands
	// over a value that cannot be painted: asking the getters here would read
	// them once and follow nothing after.
	dx := ui.AnimateTo(func() float32 {
		v := x()
		if !finite(v) {
			panic("layout: Float offset must be finite")
		}
		return v
	}, ui.Snappy)
	dy := ui.AnimateTo(func() float32 {
		v := y()
		if !finite(v) {
			panic("layout: Float offset must be finite")
		}
		return v
	}, ui.Snappy)
	return b.Style(s.Left(func() float32 { return dx.Get() }), s.Top(func() float32 { return dy.Get() })).Children(content)
}

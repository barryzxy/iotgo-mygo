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
	if !finite(x()) || !finite(y()) {
		panic("layout: Float offset must be finite")
	}
	b := ui.Box().Style(s.Position(s.Absolute))
	dx := ui.AnimateTo(func() float32 { return x() }, ui.Snappy)
	dy := ui.AnimateTo(func() float32 { return y() }, ui.Snappy)
	return b.Style(s.Left(func() float32 { return dx.Get() }), s.Top(func() float32 { return dy.Get() })).Children(content)
}

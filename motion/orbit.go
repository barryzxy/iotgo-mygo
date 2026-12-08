package motion

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrbitOptions tune an Orbit.
type OrbitOptions struct {
	Radius float32
}

// Orbit circles n items around a center.
func Orbit(n int, item func(i int), o OrbitOptions) ui.Element {
	if n < 1 || item == nil {
		panic("motion: Orbit needs n ≥ 1 and an item")
	}
	t := ui.Untrack(ui.Current().Theme)
	r, slot := positive("Orbit", "Radius", o.Radius, t.Space(12)), t.Space(8)
	turn := ui.Loop(8*time.Second, ui.Linear)
	root := ui.Box().Style(s.Width(2*r+slot), s.Height(2*r+slot), s.NoShrink(true))
	root.Draw(func(p *ui.Painter, b ui.Rect) {
		var ring ui.Path
		p.StrokePath(ring.Circle(b.X+b.W/2, b.Y+b.H/2, r), 1, s.Palette.Border)
	})
	return root.Children(func() {
		for i := range n {
			idx := i
			ui.Box().Key(idx).Style(s.Position(s.Absolute), s.Top(r), s.Left(r), s.Align(s.Center), s.Justify(s.Center), s.Width(slot), s.Height(slot), s.Dynamic(func() s.Attr {
				k := float64(turn.Get()) + float64(idx)/float64(n)
				a := 2 * math.Pi * k
				return s.Translate(r*float32(math.Cos(a)), r*float32(math.Sin(a)))
			})).Children(func() { item(idx) })
		}
	})
}

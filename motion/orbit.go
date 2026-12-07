package motion

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrbitOptions tune an Orbit.
type OrbitOptions struct {
	// Radius is the path's radius; t.Space(12) when zero.
	Radius float32
}

// Orbit circles n items around a center.
func Orbit(n int, item func(i int), o OrbitOptions) ui.Element {
	c := ui.Current()
	if n < 1 || item == nil {
		panic("motion: Orbit needs n ≥ 1 and an item")
	}
	t := c.Theme()
	r, slot := positive("Orbit", "Radius", o.Radius, t.Space(12)), t.Space(8)
	root := ui.Box().Style(s.Width(2*r+slot), s.Height(2*r+slot)).Style(s.NoShrink(true))
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
	k := float64(root.Loop("crychic.orbit", 8*time.Second, ui.Linear))
	root.Draw(func(p *ui.Painter, b ui.Rect) {
		var ring ui.Path
		p.StrokePath(ring.Circle(b.X+b.W/2, b.Y+b.H/2, r), 1, s.Palette.Border)
	})
	return root.Children(func() {
		for i := range n {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			a := 2 * math.Pi * (k + float64(i)/float64(n))
			// TODO(mygo 1.0): .Top(r) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Left(r) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			ui.Box().Style(s.Position(s.Absolute), s.Top(r), s.Left(r), s.Align(s.Center), s.Justify(s.Center)).Style(s.Width(slot), s.Height(slot)).Style(s.Translate(r*float32(math.Cos(a)), r*float32(math.Sin(a)))).Children(func() { item(i) })
		}
	})
}

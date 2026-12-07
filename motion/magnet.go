package motion

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MagnetOptions tunes how strongly and how far the pointer attracts content.
type MagnetOptions struct {
	// Intensity scales the pull toward the pointer; zero uses 0.45.
	Intensity float32
	// Range is the attract radius in pixels; zero uses 90.
	Range float32
	// Stiffness, Damping, Mass tune the return spring.
	Stiffness float64
	Damping   float64
	Mass      float64
}

// Magnet pulls content toward the pointer while it is near and springs it back
// to rest on leave. The pull fades linearly with distance across Range, so the
// edge of the radius is calm instead of snapping. Reduce-motion hosts get a
// still element that never moves.
func Magnet(content func(), o MagnetOptions) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: Magnet needs content")
	}
	if o.Intensity <= 0 {
		o.Intensity = 0.45
	}
	if o.Range <= 0 {
		o.Range = 90
	}
	// TODO(mygo 1.0): .Padding(c.Theme().Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Padding(c.Theme().Space(6)), s.Align(s.Center), s.Justify(s.Center))
	size := func() []float32 { b := root.LayoutBounds(); return []float32{b.W, b.H} }
	used := size()
	kit.Settle(root, used, size)

	// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
	x, y, over := root.PointerPosition()
	var tx, ty float32
	if over && !still() && used[0] > 0 && used[1] > 0 {
		dx, dy := x-used[0]/2, y-used[1]/2
		dist := float32(math.Hypot(float64(dx), float64(dy)))
		if dist <= o.Range {
			scale := (1 - dist/o.Range) * o.Intensity
			tx, ty = dx*scale, dy*scale
		}
	}
	sx, sy := tx, ty
	if !still() {
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.Spring) or animate the element's style with ui.Animate(…)
		sx = root.Spring("crychic.magnet.x", tx, ui.SpringOptions{
			Stiffness: orFloat(o.Stiffness, 260),
			Damping:   orFloat(o.Damping, 14),
			Mass:      orFloat(o.Mass, 0.4),
		})
		sy = root.Spring("crychic.magnet.y", ty, ui.SpringOptions{
			Stiffness: orFloat(o.Stiffness, 260),
			Damping:   orFloat(o.Damping, 14),
			Mass:      orFloat(o.Mass, 0.4),
		})
	}
	return root.Children(func() {
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		ui.Box().Style(s.Translate(sx, sy)).Children(content)
	})
}

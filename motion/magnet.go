package motion

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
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
func Magnet(c *ui.Context, content func(), o MagnetOptions) ui.Element {
	if content == nil {
		panic("motion: Magnet needs content")
	}
	if o.Intensity <= 0 {
		o.Intensity = 0.45
	}
	if o.Range <= 0 {
		o.Range = 90
	}
	root := ui.Box(c).Padding(c.Theme().Space(6)).Center()
	size := func() []float32 { b := root.LayoutBounds(); return []float32{b.W, b.H} }
	used := size()
	kit.Settle(c, root, used, size)

	x, y, over := root.PointerPosition()
	var tx, ty float32
	if over && !still(c) && used[0] > 0 && used[1] > 0 {
		dx, dy := x-used[0]/2, y-used[1]/2
		dist := float32(math.Hypot(float64(dx), float64(dy)))
		if dist <= o.Range {
			scale := (1 - dist/o.Range) * o.Intensity
			tx, ty = dx*scale, dy*scale
		}
	}
	sx, sy := tx, ty
	if !still(c) {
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
		ui.Box(c).Translate(sx, sy).Children(content)
	})
}

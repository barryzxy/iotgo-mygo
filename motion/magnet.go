package motion

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MagnetOptions tunes how strongly and how far the pointer attracts content.
type MagnetOptions struct {
	Intensity                float32
	Range                    float32
	Stiffness, Damping, Mass float64
}

// // Magnet pulls content toward the pointer while it is near and springs it
// // back on leave.
func Magnet(content func(), o MagnetOptions) ui.Element {
	if content == nil {
		panic("motion: Magnet needs content")
	}
	if o.Intensity <= 0 {
		o.Intensity = 0.45
	}
	if o.Range <= 0 {
		o.Range = 90
	}
	root := ui.Box().Style(s.Padding(ui.Untrack(ui.Current().Theme).Space(6)), s.Align(s.Center), s.Justify(s.Center))
	size := func() []float32 { b := root.LayoutBounds(); return []float32{b.W, b.H} }
	used := size()
	kit.Settle(root, used, size)

	pos := ui.NewSignal(ui.Point{})
	over := ui.NewSignal(false)
	root.OnPointerMove(func(x, y float32) {
		pos.Set(ui.Point{X: x, Y: y})
		over.Set(true)
	})
	root.OnHover(func(in bool) { over.Set(in) })

	sp := ui.SpringOptions{Stiffness: orFloat(o.Stiffness, 260), Damping: orFloat(o.Damping, 14), Mass: orFloat(o.Mass, 0.4)}
	target := func() (tx, ty float32) {
		if !over.Get() || prefersStill() || used[0] <= 0 || used[1] <= 0 {
			return 0, 0
		}
		pt := pos.Get()
		dx, dy := pt.X-used[0]/2, pt.Y-used[1]/2
		dist := float32(math.Hypot(float64(dx), float64(dy)))
		if dist <= o.Range {
			scale := (1 - dist/o.Range) * o.Intensity
			return dx * scale, dy * scale
		}
		return 0, 0
	}
	tx := func() float32 { x, _ := target(); return x }
	ty := func() float32 { _, y := target(); return y }
	var sx, sy *ui.Animated
	if still() {
		sx = ui.AnimateTo(tx, ui.Snappy)
		sy = ui.AnimateTo(ty, ui.Snappy)
	} else {
		sx = ui.Spring(tx, sp)
		sy = ui.Spring(ty, sp)
	}
	return root.Children(func() {
		ui.Box().Style(s.X(sx.Get), s.Y(sy.Get)).Children(content)
	})
}

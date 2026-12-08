package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TiltCardOptions tune the 3D tilt arc, depth, hover pop and spring return.
type TiltCardOptions struct {
	RotationFactor           float32
	Perspective              float32
	HoverScale               float32
	IsReverse                bool
	Stiffness, Damping, Mass float64
}

// TiltCard tilts toward the pointer, then springs flat.
func TiltCard(content func(), o TiltCardOptions) ui.Element {
	if content == nil {
		panic("motion: TiltCard needs content")
	}
	t := ui.Untrack(ui.Current().Theme)
	if o.RotationFactor <= 0 {
		o.RotationFactor = 16
	}
	if o.Perspective <= 0 {
		o.Perspective = t.Space(200)
	}
	if o.HoverScale <= 0 {
		o.HoverScale = 1
	}
	root := kit.Card().Style(s.Padding(t.Space(4)))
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

	sp := ui.SpringOptions{Stiffness: orFloat(o.Stiffness, 240), Damping: orFloat(o.Damping, 22), Mass: orFloat(o.Mass, 0.7)}
	rx := func() float32 {
		if !over.Get() || prefersStill() || used[0] <= 0 || used[1] <= 0 {
			return 0
		}
		dir := float32(1)
		if o.IsReverse {
			dir = -1
		}
		pt := pos.Get()
		return -(pt.Y/used[1] - 0.5) * o.RotationFactor * dir
	}
	ry := func() float32 {
		if !over.Get() || prefersStill() || used[0] <= 0 || used[1] <= 0 {
			return 0
		}
		dir := float32(1)
		if o.IsReverse {
			dir = -1
		}
		pt := pos.Get()
		return (pt.X/used[0] - 0.5) * o.RotationFactor * dir
	}
	sc := func() float32 {
		if over.Get() && !prefersStill() {
			return o.HoverScale
		}
		return 1
	}
	var arx, ary, asc *ui.Animated
	if still() {
		arx = ui.AnimateTo(rx, ui.Snappy)
		ary = ui.AnimateTo(ry, ui.Snappy)
		asc = ui.AnimateTo(sc, ui.Snappy)
	} else {
		arx = ui.Spring(rx, sp)
		ary = ui.Spring(ry, sp)
		asc = ui.Spring(sc, sp)
	}
	return root.Style(
		s.Perspective(o.Perspective),
		s.RotateX(arx.Get),
		s.RotateY(ary.Get),
		s.ScaleX(asc.Get),
		s.ScaleY(asc.Get),
	).Children(content)
}

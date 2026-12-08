package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ParallaxOptions tune a Parallax.
type ParallaxOptions struct {
	Height float32
}

// Parallax moves each layer against the pointer by its depth.
func Parallax(depths []float32, layer func(i int), o ParallaxOptions) ui.Element {
	if len(depths) == 0 || layer == nil {
		panic("motion: Parallax needs depths and a layer")
	}
	for _, d := range depths {
		finite("Parallax", float64(d))
	}
	t := ui.Untrack(ui.Current().Theme)
	root := ui.Box().Style(s.Width(s.Fill), s.Height(positive("Parallax", "Height", o.Height, t.Space(40))), s.Overflow(s.Clip), s.Radius(t.Radius))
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
	shift := t.Space(4)
	bounds := func() (w, h float32) {
		b := root.LayoutBounds()
		return b.W, b.H
	}
	return root.Children(func() {
		for i, d := range depths {
			idx, depth := i, d
			nx := func() float32 {
				if !over.Get() {
					return 0
				}
				w, _ := bounds()
				if w <= 0 {
					return 0
				}
				return pos.Get().X/w*2 - 1
			}
			ny := func() float32 {
				if !over.Get() {
					return 0
				}
				_, h := bounds()
				if h <= 0 {
					return 0
				}
				return pos.Get().Y/h*2 - 1
			}
			tx := ui.AnimateTo(func() float32 { return -nx() * depth * shift }, ui.Smooth)
			ty := ui.AnimateTo(func() float32 { return -ny() * depth * shift }, ui.Smooth)
			ui.Box().Key(idx).Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(0), s.Right(0), s.X(tx.Get), s.Y(ty.Get)).Children(func() { layer(idx) })
		}
	})
}

package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ParallaxOptions tune a Parallax.
type ParallaxOptions struct {
	// Height is the scene's height; t.Space(40) when zero.
	Height float32
}

// Parallax moves each layer against the pointer by its depth.
func Parallax(depths []float32, layer func(i int), o ParallaxOptions) ui.Element {
	c := ui.Current()
	if len(depths) == 0 || layer == nil {
		panic("motion: Parallax needs depths and a layer")
	}
	for _, d := range depths {
		finite("Parallax", float64(d))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Height(positive("Parallax", "Height", o.Height, t.Space(40))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Width(s.Fill), s.Height(positive("Parallax", "Height", o.Height, t.Space(40))), s.Overflow(s.Clip), s.Radius(t.Radius))
	size := func() []float32 { b := root.LayoutBounds(); return []float32{b.W, b.H} }
	used := size()
	kit.Settle(root, used, size)
	// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
	x, y, over := root.PointerPosition()
	var dx, dy float32
	if over && used[0] > 0 && used[1] > 0 {
		dx, dy = x/used[0]*2-1, y/used[1]*2-1
	}
	shift := t.Space(4)
	return root.Children(func() {
		for i, d := range depths {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			l := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(0), s.Right(0))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			l.Translate(l.AnimateTo("x", -dx*d*shift, ui.Smooth), l.AnimateTo("y", -dy*d*shift, ui.Smooth)).Children(func() { layer(i) })
		}
	})
}

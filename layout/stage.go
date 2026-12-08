package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stage scales fixed-size content to fit, letterboxed; scale springs.
func Stage(w, h float32, content func()) ui.Element {
	c := ui.Current()
	if !finite(w) || !finite(h) || w <= 0 || h <= 0 {
		panic("layout: Stage size must be finite and positive")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Grow(1), style.Basis(0), style.Align(style.Center), style.Justify(style.Center), style.Overflow(style.Clip), style.Radius(t.Radius), style.Background(style.Palette.Surface))
	sz := func() float32 {
		b := root.LayoutBounds()
		if b.W <= 0 || b.H <= 0 {
			win := ui.Current().Size().Get()
			if win.Width > 0 && win.Height > 0 {
				return min(win.Width/w, win.Height/h)
			}
			return 1
		}
		return min(b.W/w, b.H/h)
	}
	scale := ui.AnimateTo(sz, ui.Snappy)
	// Settle reads the tween as it paints, which follows nothing: the size
	// below is what follows the scale as it moves.
	kit.Settle(root, []float32{scale.Peek()}, func() []float32 { return []float32{scale.Peek()} })
	return root.Children(func() {
		ui.Box().Style(
			style.Width(func() float32 { return w * scale.Get() }),
			style.Height(func() float32 { return h * scale.Get() }),
			style.NoShrink(true),
		).Children(content)
	})
}

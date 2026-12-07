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
	t := c.Theme()
	root := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Overflow(style.Clip), style.Radius(t.Radius), style.Background(style.Palette.Surface))
	r := root.LayoutBounds()
	kit.Settle(root, []float32{r.W, r.H}, func() []float32 { b := root.LayoutBounds(); return []float32{b.W, b.H} })
	k := float32(1)
	if r.W > 0 && r.H > 0 {
		k = min(r.W/w, r.H/h)
	}
	return root.Children(func() {
		b := ui.Box().Style(style.Width(w), style.Height(h)).Style(style.NoShrink(true))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		s := b.AnimateTo("k", k, ui.Snappy)
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		b.Style(style.ScaleX(s), style.ScaleY(s)).Children(content)
	})
}

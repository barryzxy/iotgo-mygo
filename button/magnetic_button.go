package button

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MagneticButton leans toward the pointer and springs back.
func MagneticButton(label string) ui.Element {
	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	bounds := root.LayoutBounds()
	kit.Settle(root, []float32{bounds.W, bounds.H}, func() []float32 {
		b := root.LayoutBounds()
		return []float32{b.W, b.H}
	})
	var tx, ty float32
	// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
	if x, y, over := root.PointerPosition(); over {
		if bounds.W > 0 && bounds.H > 0 {
			tx = (x/bounds.W - 0.5) * 8
			ty = (y/bounds.H - 0.5) * 8
		}
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	mx := root.AnimateTo("mx", tx, ui.Snappy)
	my := root.AnimateTo("my", ty, ui.Snappy)
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	root.Style(s.Translate(mx, my)).Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
	root.OnClick(func() {
		sound.Play(sound.Tap)
	})
	return root
}

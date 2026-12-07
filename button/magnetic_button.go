package button

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MagneticButton leans toward the pointer and springs back.
func MagneticButton(label string) ui.Element {
	aimX := ui.NewSignal(float32(0))
	aimY := ui.NewSignal(float32(0))
	mx := ui.AnimateTo(func() float32 { return aimX.Get() }, ui.Snappy)
	my := ui.AnimateTo(func() float32 { return aimY.Get() }, ui.Snappy)

	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	bounds := root.LayoutBounds()
	kit.Settle(root, []float32{bounds.W, bounds.H}, func() []float32 {
		b := root.LayoutBounds()
		return []float32{b.W, b.H}
	})
	root.OnPointerMove(func(x, y float32) {
		b := root.LayoutBounds()
		if b.W > 0 && b.H > 0 {
			aimX.Set((x/b.W - 0.5) * 8)
			aimY.Set((y/b.H - 0.5) * 8)
		}
	})
	root.OnHover(func(in bool) {
		if !in {
			aimX.Set(0)
			aimY.Set(0)
		}
	})
	ui.OnFrame(func(ui.Frame) bool { return mx.Get() != aimX.Get() || my.Get() != aimY.Get() })
	root.Style(s.Dynamic(func() s.Attr { return s.Translate(mx.Get(), my.Get()) })).Children(func() {
		ui.Text(label).Style(s.SingleLine(true))
	})
	root.OnClick(func() {
		sound.Play(sound.Tap)
	})
	return root
}

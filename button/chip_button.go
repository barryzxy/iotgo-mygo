package button

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChipButton is a pill toggle with an animated fill.
func ChipButton(label string, on *bool) ui.Element {
	if on == nil {
		panic("button: ChipButton needs state")
	}
	state := ptrBool(on)
	tint := ui.AnimateTo(func() float32 { return unit(state.Get()) }, ui.Snappy)
	root := textBase(label).Style(s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Checked(func() bool { return state.Get() })
	root.Style(s.Dynamic(func() s.Attr {
		fill := s.Palette.Accent.Alpha(0.12 * tint.Get())
		ink := s.Palette.Text
		if state.Get() {
			ink = s.Palette.Accent
		}
		return s.Of(s.Background(fill), s.TextColor(ink))
	})).Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
	kit.Click(root, sound.Toggle, func() {
		togglePtr(state, on)
		kit.Log("ChipButton", "toggled", "on", state.Get())
	})
	return root
}

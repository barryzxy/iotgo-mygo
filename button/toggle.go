package button

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Toggle stays pressed with an animated tint.
func Toggle(label string, on *bool) ui.Element {
	if on == nil {
		panic("button: Toggle needs state")
	}
	state := ptrBool(on)
	b := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Checked(func() bool { return state.Get() })
	b.Style(s.Dynamic(func() s.Attr {
		if state.Get() {
			return s.Of(
				s.Background(theme.AccentSoft()),
				s.TextColor(s.Palette.Accent),
			)
		}
		return s.Of(
			surface(s.Palette.Surface, s.Palette.SurfaceHover, s.Palette.SurfacePressed),
			s.TextColor(s.Palette.Text),
		)
	})).Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
	kit.Click(b, sound.Toggle, func() {
		togglePtr(state, on)
		kit.Log("Toggle", "toggled", "on", state.Get())
	})
	return b
}

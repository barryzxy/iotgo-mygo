package button

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Toggle stays pressed with an animated tint.
func Toggle(label string, on *bool) ui.Element {
	if on == nil {
		panic("button: Toggle needs state")
	}

	b := textBase(label).Checked(*on).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	bg, fg := s.Palette.Surface, s.Palette.Text
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if *on {
		bg, fg = s.Palette.Accent.Alpha(0.16), s.Palette.Accent
	} else if b.Pressed() {
		bg = s.Palette.SurfacePressed
	} else if b.Hovered() {
		bg = s.Palette.SurfaceHover
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get)).
		Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
	kit.Click(b, sound.Toggle, func() {
		*on = !*on
		b.SetChanged()
		kit.Log("Toggle", "toggled", "on", *on)
	})
	return b
}

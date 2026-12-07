package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChipButton is a filter chip toggling with a growing check.
func ChipButton(label string, on *bool) ui.Element {
	if on == nil {
		panic("button: ChipButton needs state")
	}

	root := textBase(label).Style(s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Checked(*on)
	bg, fg := s.Palette.Surface, s.Palette.Text
	if *on {
		bg, fg = s.Palette.Accent.Alpha(0.16), s.Palette.Accent
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(fg)).Children(func() {
		check := ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		scale := check.AnimateTo("show", unit(*on), ui.Snappy)
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		check.Style(s.ScaleX(scale), s.ScaleY(scale)).Style(ui.LiveOpacity(scale))
		ui.Text(label).Style(s.SingleLine(true))
	})
	// TODO(mygo 1.0): this handler changes *on, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*on = !*on
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("ChipButton", "toggled", "on", *on)
	})
	return root
}

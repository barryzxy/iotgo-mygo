package choice

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// iconToggle is a toggle whose icon swaps and lifts.
func iconToggle(component, label, off, on string, value *bool, lift float32) ui.Element {
	c := ui.Current()
	if label == "" || value == nil {
		panic("choice: " + component + " needs a label and state")
	}
	glyphs := [2]*ui.SVG{icon.Must(off), icon.Must(on)}
	t := c.Theme()
	b := ui.ToggleBase(value).Label(label).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Radius(t.Radius))
	shown := *value
	bg, fg := s.Color{}, s.Palette.TextMuted
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case shown:
		bg, fg = s.Palette.Accent.Alpha(0.12), s.Palette.Accent
	case b.Hovered():
		bg, fg = s.Palette.SurfaceHover, s.Palette.Text
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, quick).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, quick).Get))
	kit.Press(b).Children(func() {
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		ui.Icon(glyphs[int(unit(shown))]).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{}).
			AnimatePose(s.Transform{Y: -lift * unit(shown)}, ui.Bouncy)
	})
	kit.Change(b, sound.Toggle, func() {
		kit.Log(component, "toggled", "on", *value)
	})
	return b
}

// IconToggle is a pressable icon that swaps when toggled.
func IconToggle(label, offIcon, onIcon string, on *bool) ui.Element {
	return iconToggle("IconToggle", label, offIcon, onIcon, on, 0)
}

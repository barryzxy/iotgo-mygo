package button

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// fabBase returns a floating action without its cue.
func fabBase(label, iconName string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(t.Space(14)), s.Height(t.Space(14))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.TextColor(s.Palette.
		AccentText), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 6, Spread: 0, Color: kit.Shade(0.18)})))
	bg := s.Palette.Accent
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Pressed() {
		bg = s.Palette.AccentPressed
	} else if b.Hovered() {
		bg = s.Palette.AccentHover
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Children(func() {
		ui.Icon(icon.Must(iconName)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
	})
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	scale := b.Keyframes("arrive", []ui.Keyframe{
		{Value: 0.5},
		{At: 160 * time.Millisecond, Value: 1.08, Ease: ui.EaseOut},
		{At: 240 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
	})
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	return b.Style(s.ScaleX(scale), s.ScaleY(scale))
}

// Fab bounces in with a pop cue.
func Fab(label, iconName string) ui.Element {
	b := fabBase(label, iconName)
	kit.Clicked(b, sound.Pop)
	return b
}

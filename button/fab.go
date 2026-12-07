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
	b := kit.Press(ui.ButtonBase().Label(label).Size(t.Space(14), t.Space(14)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.TextColor(s.Palette.
		AccentText), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 6, Spread: 0, Color: kit.Shade(0.18)})))
	bg := s.Palette.Accent
	if b.Pressed() {
		bg = s.Palette.AccentPressed
	} else if b.Hovered() {
		bg = s.Palette.AccentHover
	}
	b.Background(b.AnimateColor("bg", bg, ui.Snappy)).Children(func() {
		ui.Icon(icon.Must(iconName)).Size(theme.IconSizePx, theme.IconSizePx)
	})
	scale := b.Keyframes("arrive", []ui.Keyframe{
		{Value: 0.5},
		{At: 160 * time.Millisecond, Value: 1.08, Ease: ui.EaseOut},
		{At: 240 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
	})
	return b.Scale(scale, scale)
}

// Fab bounces in with a pop cue.
func Fab(label, iconName string) ui.Element {
	b := fabBase(label, iconName)
	kit.Clicked(b, sound.Pop)
	return b
}

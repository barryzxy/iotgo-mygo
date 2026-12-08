package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// fabBase returns a floating action without its cue.
func fabBase(label, iconName string) ui.Element {
	return fabBaseDyn(label, func() string { return iconName })
}

func fabBaseDyn(label string, iconName func() string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return kit.Press(ui.ButtonBase().Label(label).Style(
		s.Width(t.Space(14)), s.Height(t.Space(14)),
		s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.TextColor(s.Palette.AccentText),
		s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 6, Spread: 0, Color: kit.Shade(0.18)}),
		surface(s.Palette.Accent, s.Palette.AccentHover, s.Palette.AccentPressed),
		kit.Pop,
	)).Children(func() {
		ui.Icon(func() *ui.SVG { return icon.Must(iconName()) }).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
	})
}

// Fab bounces in with a pop cue.
func Fab(label, iconName string) ui.Element {
	return kit.Click(fabBase(label, iconName), sound.Pop, nil)
}

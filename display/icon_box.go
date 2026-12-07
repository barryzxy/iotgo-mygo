package display

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IconBoxOptions tune an IconBox.
type IconBoxOptions struct {
	// Color tints the box and icon; zero is Accent.
	Color s.Color
}

// IconBox is an icon in a tinted rounded square.
func IconBox(name string, o IconBoxOptions) ui.Element {
	c := ui.Current()
	if o.Color.A == 0 {
		o.Color = s.Palette.Accent
	}
	t := c.Theme()
	box := ui.Column().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Style(s.Width(t.Space(10)), s.Height(t.Space(10)))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	box.Style(s.Background(ui.AnimateColorTo(func() s.Color { return o.Color.Alpha(0.14) }, ui.Snappy).Get)).Children(func() {
		// TODO(mygo 1.0): .TextColor(box.AnimateColor("icon", o.Color, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return o.Color }, ui.Snappy).Get))
	})
	return box
}

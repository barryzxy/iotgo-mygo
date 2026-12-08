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
	t := ui.Untrack(c.Theme)
	box := ui.Column().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Style(s.Width(t.Space(10)), s.Height(t.Space(10)))
	box.Style(s.Background(ui.AnimateColorTo(func() s.Color { return o.Color.Alpha(0.14) }, ui.Snappy).Get)).Children(func() {
		ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return o.Color }, ui.Snappy).Get))
	})
	return box
}

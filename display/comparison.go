package display

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Comparison shows before and after values with an arrow.
func Comparison(before, after float64) ui.Element {
	c := ui.Current()
	t := c.Theme()
	color := s.Palette.TextMuted
	if after > before {
		color = s.Palette.Success
	} else if after < before {
		color = s.Palette.Danger
	}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		kit.Muted(formatNumber(before))
		ui.Icon(icon.Must("arrow-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
		kit.Numeric(formatNumber(after)).Style(s.TextColor(color), s.FontWeight(s.Bold))
	})
}

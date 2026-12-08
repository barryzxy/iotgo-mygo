package display

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Comparison shows before and after values with an arrow.
func Comparison(before, after func() float64) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	locale := formatLocale()
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		kit.Muted(func() string { return formatNumberLocale(locale, before()) })
		ui.Icon(icon.Must("arrow-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
		kit.Numeric(func() string { return formatNumberLocale(locale, after()) }).Style(s.Dynamic(func() s.Attr {
			if after() > before() {
				return s.TextColor(s.Palette.Success)
			}
			if after() < before() {
				return s.TextColor(s.Palette.Danger)
			}
			return s.TextColor(s.Palette.TextMuted)
		}), s.FontWeight(s.Bold))
	})
}

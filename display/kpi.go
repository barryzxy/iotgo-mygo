package display

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KPI pairs a big number with a sliding trend arrow.
func KPI(label string, value, delta float64) ui.Element {
	c := ui.Current()
	if !finite(delta) {
		panic("display: KPI delta must be finite")
	}
	t := c.Theme()
	name, color := "minus", s.Palette.TextMuted
	if delta > 0 {
		name, color = "trending-up", s.Palette.Success
	} else if delta < 0 {
		name, color = "trending-down", s.Palette.Danger
	}
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1))).Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(label).Style(s.FontSize(t.Rem(0.85)))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(formatNumber(value)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(2)))
			arrow := ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(color))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(arrow, s.Transform{X: -4}, 0)
		})
	})
}

package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BannerStat is one figure in the day's summary.
type BannerStat struct{ Label, Value string }

// WelcomeBannerOptions add an icon and up to four stats.
type WelcomeBannerOptions struct {
	Icon  string
	Stats []BannerStat
}

// WelcomeBanner shows a greeting with the day's summary and stats.
func WelcomeBanner(greeting, summary string, o WelcomeBannerOptions) ui.Element {
	c := ui.Current()
	if greeting == "" || summary == "" || len(o.Stats) > 4 {
		panic(fmt.Sprintf("dashboard: WelcomeBanner %q needs a greeting, a summary and at most four stats", greeting))
	}
	for _, s := range o.Stats {
		if s.Label == "" || s.Value == "" {
			panic(fmt.Sprintf("dashboard: WelcomeBanner %q stat needs a label and a value", greeting))
		}
	}
	def(&o.Icon, "sun")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(theme.InsetCard.Pad()), style.Radius(t.Radius), style.Background(style.Palette.Accent), style.TextColor(style.Palette.AccentText)).
		Role(ui.RoleGroup)
	kit.Arrive(root, style.Transform{Y: t.Space(3)}, 0)
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(t.Space(11)), style.Height(t.Space(11))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(style.Palette.AccentText.Alpha(0.18))).
				Children(func() { ui.Icon(icon.Must(o.Icon)).Style(style.Width(20), style.Height(20)) })
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				ui.Text(greeting).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.4)), style.Width(style.Fill))
				ui.Text(summary).Style(style.FontSize(t.Rem(0.85)), style.TextColor(style.Palette.AccentText.Alpha(0.85)), style.Width(style.Fill))
			})
		})
		if len(o.Stats) > 0 {
			stats := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
			stats.Children(func() {
				for i, s := range o.Stats {
					box := ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(0.25)), style.Padding(theme.InsetRow.Pad()), style.Radius(t.Radius)).Key(i)
					boxHot := kit.Hover(box)

					box.Style(style.Background(ui.AnimateColorTo(func() style.Color {
						return style.Palette.AccentText.Alpha(0.14 + 0.08*unit(boxHot.Get()))
					}, ui.Snappy).Get))
					kit.Stagger(stats, box, i).Children(func() {
						kit.Numeric(s.Value).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.1)), style.Width(style.Fill), style.SingleLine(true))
						ui.Text(s.Label).Style(style.FontSize(t.Rem(0.7)), style.TextColor(style.Palette.AccentText.Alpha(0.8)), style.Width(style.Fill), style.SingleLine(true))
					})
				}
			})
		}
	})
	return root
}

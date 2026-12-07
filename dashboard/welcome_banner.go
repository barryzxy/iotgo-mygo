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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(theme.InsetCard.Pad()), style.Radius(t.Radius), style.Background(style.Palette.Accent), style.TextColor(style.Palette.AccentText)).
		Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, style.Transform{Y: t.Space(3)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): .Background(style.Palette.AccentText.Alpha(0.18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Size(t.Space(11), t.Space(11)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(style.Palette.AccentText.Alpha(0.18))).
				Children(func() { ui.Icon(icon.Must(o.Icon)).Size(20, 20) })
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(greeting).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.4)), style.Width(style.Fill))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(style.Palette.AccentText.Alpha(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(summary).Style(style.FontSize(t.Rem(0.85)), style.TextColor(style.Palette.AccentText.Alpha(0.85)), style.Width(style.Fill))
			})
		})
		if len(o.Stats) > 0 {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			stats := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
			stats.Children(func() {
				for i, s := range o.Stats {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					box := ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(0.25)), style.Padding(theme.InsetRow.Pad()), style.Radius(t.Radius))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					box.Background(box.AnimateColor("bg", style.Palette.AccentText.Alpha(0.14+0.08*unit(box.Hovered())), ui.Snappy))
					kit.Stagger(stats, box, i).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(s.Value).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.1)), style.Width(style.Fill), style.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(style.Palette.AccentText.Alpha(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(s.Label).Style(style.FontSize(t.Rem(0.7)), style.TextColor(style.Palette.AccentText.Alpha(0.8)), style.Width(style.Fill), style.SingleLine(true))
					})
				}
			})
		}
	})
	return root
}

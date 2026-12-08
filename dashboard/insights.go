package dashboard

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Insight is one generated insight; Metric is a signed figure.
type Insight struct {
	Title, Body, Icon, Metric string
}

// InsightsOptions word the card.
type InsightsOptions struct{ Title, Empty string }

// Insights lists generated insight cards, staggered in.
func Insights(cards []Insight, o InsightsOptions) ui.Element {
	c := ui.Current()
	names := make([]string, len(cards))
	for i, card := range cards {
		if card.Body == "" {
			panic(fmt.Sprintf("dashboard: Insights card %q needs a body", card.Title))
		}
		names[i] = card.Title
	}
	unique("Insights", names)
	def(&o.Title, "Insights")
	def(&o.Empty, "No insights yet")
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		kit.CardHead("sparkles", o.Title, nil)
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()))
		list.Children(func() {
			if len(cards) == 0 {
				// 1.0 的进出场是属性：kit.Enter 里已经打包了 s.Enter/s.Exit 与 ui.Animate。
				ui.Column().Key("empty").Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(theme.InsetSection.Pad()), kit.Enter).
					Children(func() {
						ui.Icon(icon.Must("lightbulb")).Style(s.Width(20), s.Height(20)).Style(s.TextColor(s.Palette.TextMuted))
						kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
					})
			}
			for i, card := range cards {
				glyph := card.Icon
				if glyph == "" {
					glyph = "lightbulb"
				}
				panel := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius)).Key(card.Title)
				panelHot := kit.
					Hover(panel)

				panel.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Surface.Mix(t.SurfaceHover, unit(panelHot.Get()))
				}, ui.Snappy).Get))
				kit.Stagger(list, panel, i).Children(func() {
					tile(glyph, palette(t, i))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Text(card.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
							switch {
							case card.Metric == "":
							case strings.HasPrefix(card.Metric, "+") || falling(card.Metric):
								deltaChip(card.Metric)
							default:
								kit.Chip(card.Metric, s.Palette.Accent)
							}
						})
						ui.Text(card.Body).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill))
					})
				})
			}
		})
	})
	return root
}

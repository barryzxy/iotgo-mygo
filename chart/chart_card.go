package chart

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChartCardOptions tune a ChartCard.
type ChartCardOptions struct {
	// Delta prints the change; "%+.1f%%" when empty.
	Delta string
	// Down marks a fall as good, as for costs.
	Down bool
}

// ChartCard frames a chart under a title, value and change.
func ChartCard(title, value string, delta float64, o ChartCardOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || content == nil {
		panic("chart: ChartCard needs a title and content")
	}
	finite("ChartCard", title, delta)
	def(&o.Delta, "%+.1f%%")
	t := ui.Untrack(c.Theme)
	good := (delta >= 0) != o.Down
	ink, glyph := s.Palette.Success, "trending-up"
	if delta < 0 {
		glyph = "trending-down"
	}
	if !good {
		ink = s.Palette.Danger
	}
	card := kit.Card().Style(s.Width(s.Fill), s.Padding(t.Space(4)), s.Gap(t.Space(3)))
	kit.Arrive(card, s.Transform{Y: t.Space(2)}, 0)
	return card.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(2))).Children(func() {
			kit.Muted(title).Style(s.Grow(1), s.FontSize(t.Rem(0.85)))
			badge := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999))
			badge.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.12) }, ui.Snappy).Get)).Children(func() {
				ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(ink)).ContentTransition(ui.ContentTransition{})
				kit.Numeric(fmt.Sprintf(o.Delta, delta)).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(ink)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
		kit.Numeric(value).Style(s.FontSize(t.Rem(1.6)), s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{Numeric: true})
		content()
	})
}

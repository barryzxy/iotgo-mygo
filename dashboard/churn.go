package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChurnOptions word the card; Change takes the point change.
type ChurnOptions struct{ Title, Change, Note string }

// Churn shows the rate and trend; a rise reads red.
func Churn(rate float64, points []Point, o ChurnOptions) ui.Element {
	c := ui.Current()
	if rate < 0 || rate > 100 || !finite(rate) || len(points) < 2 {
		panic("dashboard: Churn needs a rate in [0,100] and two points")
	}
	for _, point := range points {
		if point.Value < 0 || point.Value > 100 {
			panic(fmt.Sprintf("dashboard: Churn point %q must be in [0,100]", point.Label))
		}
	}
	def(&o.Title, "Churn rate")
	def(&o.Change, "%+.1f pts")
	t := c.Theme()
	change := points[len(points)-1].Value - points[len(points)-2].Value
	ink, glyph := s.Palette.Success, "trending-down"
	if change > 0 {
		ink, glyph = s.Palette.Danger, "trending-up"
	}
	root := card()
	root.Children(func() {
		kit.CardHead("user-minus", o.Title, func() { tone(fmt.Sprintf(o.Change, change), ink, glyph) })
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf("%.1f%%", rate)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.8)), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
				if o.Note != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
				}
			})
			// TODO(mygo 1.0): .Height(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			series("Churn", points, s.Palette.Danger).Style(s.Height(t.Space(20)))
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(points[0].Label).Style(s.FontSize(t.Rem(0.7)), s.Grow(1))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(points[len(points)-1].Label).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
			})
		})
	})
	return root
}

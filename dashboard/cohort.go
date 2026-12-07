package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CohortRow is one cohort, its size and retention by period.
type CohortRow struct {
	Label  string
	Size   int
	Values []float64
}

// CohortOptions word the grid; Period and Users take numbers.
type CohortOptions struct{ Title, Period, Users string }

// Cohort shades a retention grid; hover reads a cell.
func Cohort(rows []CohortRow, o CohortOptions) ui.Element {
	c := ui.Current()
	if len(rows) == 0 {
		panic("dashboard: Cohort needs rows")
	}
	names, cols := make([]string, len(rows)), 0
	for i, row := range rows {
		if row.Size < 0 || len(row.Values) == 0 || len(row.Values) > 12 {
			panic(fmt.Sprintf("dashboard: Cohort %q needs a size of zero or more and 1–12 values", row.Label))
		}
		for _, v := range row.Values {
			if v < 0 || v > 1 || !finite(v) {
				panic(fmt.Sprintf("dashboard: Cohort %q values must be in [0,1]", row.Label))
			}
		}
		names[i] = row.Label
		cols = max(cols, len(row.Values))
	}
	unique("Cohort", names)
	def(&o.Title, "Retention")
	def(&o.Period, "Week %d")
	def(&o.Users, "%s users")
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("grid-3x3", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		body := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()))
		body.Children(func() {
			hover, at := -1, -1
			cell := t.Space(11)
			ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill)).Children(func() {
				// TODO(mygo 1.0): .MinWidth(t.Space(22) + float32(cols)*(cell+t.Space(0.5))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				grid := ui.Column().Style(s.Width(s.Fill), s.MinWidth(t.Space(22)+float32(cols)*(cell+t.Space(0.5))), s.Gap(t.Space(0.5)))
				grid.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .Width(t.Space(22)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Width(t.Space(22)), s.NoShrink(true))
						for j := range cols {
							// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
							c.Key(j)
							// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .MinWidth(cell) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(fmt.Sprintf(o.Period, j)).Style(s.FontSize(t.Rem(0.65)), s.Grow(1), s.Basis(0), s.MinWidth(cell), s.TextAlign(s.Center), s.SingleLine(true))
						}
					})
					for i, row := range rows {
						c.Key(row.Label)
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						line := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Align(s.Stretch))
						kit.Stagger(grid, line, i).Children(func() {
							// TODO(mygo 1.0): .Width(t.Space(22)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Column().Style(s.Width(t.Space(22)), s.NoShrink(true), s.Justify(s.Center)).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(row.Label).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(fmt.Sprintf(o.Users, number(row.Size))).Style(s.FontSize(t.Rem(0.65)), s.Width(s.Fill), s.SingleLine(true))
							})
							for j := range cols {
								c.Key(j)
								if j >= len(row.Values) {
									// TODO(mygo 1.0): .MinWidth(cell) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(cell))
									continue
								}
								v := row.Values[j]
								// TODO(mygo 1.0): .MinWidth(cell) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .Radius(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								box := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(cell), s.Align(s.Center), s.Justify(s.Center), s.Padding(t.Space(1.5), 0), s.Radius(t.Space(0.75)), s.BorderWidth(1), s.BorderColor(s.Transparent))
								// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
								if box.Hovered() {
									hover, at = i, j
								}
								// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
								// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
								// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
								// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
								box.Background(box.AnimateColor("shade", s.Palette.Accent.Alpha(0.08+0.82*float32(v)), ui.Snappy)).
									BorderColor(box.AnimateColor("edge", s.Palette.Text.Alpha(0.6*unit(box.Hovered())), ui.Snappy))
								ink := s.Palette.Text
								if v > 0.55 {
									ink = s.Palette.AccentText
								}
								box.Children(func() {
									// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									kit.Numeric(fmt.Sprintf("%.0f%%", 100*v)).Style(s.FontSize(t.Rem(0.7)), s.TextColor(ink), s.NoShrink(true))
								})
							}
						})
					}
				})
			})
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				if hover < 0 {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(" ").Style(s.FontSize(t.Rem(0.75)))
					return
				}
				row := rows[hover]
				text := fmt.Sprintf("%s · %s · %.0f%%", row.Label, fmt.Sprintf(o.Period, at), 100*row.Values[at])
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(text).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.Wrap(true)).ContentTransition(ui.ContentTransition{})
			})
		})
	})
	return root
}

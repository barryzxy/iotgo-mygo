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
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		kit.CardHead("grid-3x3", o.Title, nil)
		body := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()))
		body.Children(func() {
			// 悬停的格子由所有格子共享：[行, 列] 放一根信号，读数行用 DynamicOn 跟着它重建。
			hot := ui.NewSignal([2]int{-1, -1})
			cell := t.Space(11)
			ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill)).Children(func() {
				grid := ui.Column().Style(s.Width(s.Fill), s.MinWidth(t.Space(22)+float32(cols)*(cell+t.Space(0.5))), s.Gap(t.Space(0.5)))
				grid.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
						ui.Box().Style(s.Width(t.Space(22)), s.NoShrink(true))
						for j := range cols {
							kit.Muted(fmt.Sprintf(o.Period, j)).Style(s.FontSize(t.Rem(0.65)), s.Grow(1), s.Basis(0), s.MinWidth(cell), s.TextAlign(s.Center), s.SingleLine(true)).Key(j)
						}
					})
					for i, row := range rows {
						line := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Align(s.Stretch)).Key(row.Label)
						kit.Stagger(grid, line, i).Children(func() {
							ui.Column().Style(s.Width(t.Space(22)), s.NoShrink(true), s.Justify(s.Center)).Children(func() {
								ui.Text(row.Label).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
								kit.Muted(fmt.Sprintf(o.Users, number(row.Size))).Style(s.FontSize(t.Rem(0.65)), s.Width(s.Fill), s.SingleLine(true))
							})
							for j := range cols {
								if j >= len(row.Values) {
									ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(cell)).Key(j)
									continue
								}
								v := row.Values[j]
								box := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(cell), s.Align(s.Center), s.Justify(s.Center), s.Padding(t.Space(1.5), 0), s.Radius(t.Space(0.75)), s.BorderWidth(1), s.BorderColor(s.Transparent)).Key(j)
								boxHot := kit.Hover(box)

								box.OnHover(func(in bool) {
									if in {
										hot.Set([2]int{i, j})
									} else if hot.Get() == [2]int{i, j} {
										hot.Set([2]int{-1, -1})
									}
								})
								box.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.08 + 0.82*float32(v)) }, ui.Snappy).Get)).Style(s.BorderColor(ui.AnimateColorTo(func() s.Color {
									return s.Palette.Text.Alpha(0.6 * unit(boxHot.Get()))
								}, ui.Snappy).Get))
								ink := s.Palette.Text
								if v > 0.55 {
									ink = s.Palette.AccentText
								}
								box.Children(func() {
									kit.Numeric(fmt.Sprintf("%.0f%%", 100*v)).Style(s.FontSize(t.Rem(0.7)), s.TextColor(ink), s.NoShrink(true))
								})
							}
						})
					}
				})
			})
			ui.DynamicOn(hot.Get, func(pos [2]int) {
				ui.Row().Style(s.Width(s.Fill)).Children(func() {
					if pos[0] < 0 {
						kit.Muted(" ").Style(s.FontSize(t.Rem(0.75)))
						return
					}
					row := rows[pos[0]]
					text := fmt.Sprintf("%s · %s · %.0f%%", row.Label, fmt.Sprintf(o.Period, pos[1]), 100*row.Values[pos[1]])
					kit.Muted(text).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.Wrap(true)).ContentTransition(ui.ContentTransition{})
				})
			})
		})
	})
	return root
}

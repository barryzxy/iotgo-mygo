package marketing

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Cell is a plan's entry or its mark.
type Cell struct {
	Included bool
	Text     string
}

// CompareRow is one feature across the plans.
type CompareRow struct {
	Feature string
	Cells   []Cell
}

// PlanCompareOptions word the matrix; Highlight tints one plan.
type PlanCompareOptions struct{ Title, Highlight, Yes, No string }

// PlanCompare is a feature matrix; it scrolls when narrow.
func PlanCompare(plans []string, rows []CompareRow, o PlanCompareOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Compare plans")
	def(&o.Yes, "Included")
	def(&o.No, "Not included")
	if len(plans) == 0 || len(plans) > 6 || len(rows) == 0 || o.Highlight != "" && !slices.Contains(plans, o.Highlight) {
		panic(fmt.Sprintf("marketing: PlanCompare %q needs 1 to 6 plans, rows and a highlight among the plans", o.Title))
	}
	unique("PlanCompare", plans)
	features := make([]string, len(rows))
	for i, r := range rows {
		if len(r.Cells) != len(plans) {
			panic(fmt.Sprintf("marketing: PlanCompare row %q has %d cells for %d plans", r.Feature, len(r.Cells), len(plans)))
		}
		features[i] = r.Feature
	}
	unique("PlanCompare", features)
	t := c.Theme()
	cell, name, gap := t.Space(20), t.Space(36), t.Space(1)
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("table-2", o.Title, nil)
		view := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill))
		// The width settles after the first paint; the grid follows it.
		seen := ui.NewSignal(view.LayoutBounds().W)
		kit.Settle(view, []float32{seen.Peek()}, func() []float32 {
			seen.Set(view.LayoutBounds().W)
			return []float32{seen.Peek()}
		})
		view.Children(func() {
			wide := func() float32 { return max(seen.Get(), name+float32(len(plans))*(cell+gap)+t.Space(6)) }
			grid := ui.Column().Style(s.Width(wide), s.Padding(t.Space(1.5), t.Space(3)))
			grid.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(gap), s.Padding(t.Space(1.5), 0)).Children(func() {
					ui.Box().Style(s.Width(name), s.NoShrink(true))
					for i, p := range plans {
						lit := p == o.Highlight
						ui.Text(p).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(t.Text.Mix(t.Accent, unit(lit))), s.Grow(1), s.Basis(0), s.MinWidth(cell), s.TextAlign(s.Center), s.SingleLine(true)).Key(i)

					}
				})
				for i, r := range rows {
					line := ui.Row().Style(s.Width(s.Fill), s.Gap(gap), s.Align(s.Center), s.Padding(t.Space(2), 0), s.Radius(t.Radius)).Key(strconv.Quote(r.Feature))
					lineHot := kit.Hover(
						line)

					line.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Background.Mix(t.SurfaceHover, 0.5*unit(i%2 == 0)+0.5*unit(lineHot.Get()))
					}, ui.Snappy).Get))
					kit.Stagger(grid, line, i).Children(func() {
						ui.Text(r.Feature).Style(s.FontSize(t.Rem(0.8)), s.Width(name), s.NoShrink(true), s.Padding(0, t.Space(2)))
						for j, x := range r.Cells {
							box := ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(cell), s.Justify(s.Center), s.Align(s.Center)).Key(j)
							box.Children(func() {
								switch {
								case x.Text != "":
									ui.Text(x.Text).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
								case x.Included:
									glyph("check", 16).Style(s.TextColor(s.Palette.Success)).Label(o.Yes)
								default:
									glyph("minus", 16).Style(s.TextColor(s.Palette.TextMuted.Alpha(0.6))).Label(o.No)
								}
							})
						}
					})
				}
			})
		})
	})
	return root
}

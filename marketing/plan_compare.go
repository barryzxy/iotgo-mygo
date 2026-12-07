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
		seen := view.LayoutBounds().W
		kit.Settle(view, []float32{seen}, func() []float32 { return []float32{view.LayoutBounds().W} })
		view.Children(func() {
			// TODO(mygo 1.0): .Width(max(seen, name+float32(len(plans))*(cell+gap)+t.Space(6))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			grid := ui.Column().Style(s.Width(max(seen, name+float32(len(plans))*(cell+gap)+t.Space(6))), s.Padding(t.Space(1.5), t.Space(3)))
			grid.Children(func() {
				// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(gap), s.Padding(t.Space(1.5), 0)).Children(func() {
					// TODO(mygo 1.0): .Width(name) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Width(name), s.NoShrink(true))
					for i, p := range plans {
						// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
						c.Key(i)
						lit := p == o.Highlight
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.Accent, unit(lit))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MinWidth(cell) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(p).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(t.Text.Mix(t.Accent, unit(lit))), s.Grow(1), s.Basis(0), s.MinWidth(cell), s.TextAlign(s.Center), s.SingleLine(true))
					}
				})
				for i, r := range rows {
					c.Key(strconv.Quote(r.Feature))
					// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					line := ui.Row().Style(s.Width(s.Fill), s.Gap(gap), s.Align(s.Center), s.Padding(t.Space(2), 0), s.Radius(t.Radius))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					line.Background(line.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, 0.5*unit(i%2 == 0)+0.5*unit(line.Hovered())), ui.Snappy))
					kit.Stagger(grid, line, i).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Width(name) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(r.Feature).Style(s.FontSize(t.Rem(0.8)), s.Width(name), s.NoShrink(true), s.Padding(0, t.Space(2)))
						for j, x := range r.Cells {
							c.Key(j)
							// TODO(mygo 1.0): .MinWidth(cell) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							box := ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(cell), s.Justify(s.Center), s.Align(s.Center))
							box.Children(func() {
								switch {
								case x.Text != "":
									// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									ui.Text(x.Text).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
								case x.Included:
									glyph("check", 16).Style(s.TextColor(s.Palette.Success)).Label(o.Yes)
								default:
									// TODO(mygo 1.0): .TextColor(s.Palette.TextMuted.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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

package project

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TeamWeek is one person's weekly loads; 1 is full capacity.
type TeamWeek struct {
	Person string
	Loads  []float64
}

// TeamLoadOptions word the card; Weeks names each column.
type TeamLoadOptions struct {
	Title, Week string
	Weeks       []string
}

// TeamLoad shows weeks by person shaded.
func TeamLoad(weeks []TeamWeek, o TeamLoadOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Team load")
	def(&o.Week, "W%d")
	if len(weeks) == 0 || len(weeks[0].Loads) == 0 || len(weeks[0].Loads) > 8 {
		panic(fmt.Sprintf("project: TeamLoad %q needs people and 1 to 8 weeks", o.Title))
	}
	n := len(weeks[0].Loads)
	if o.Weeks == nil {
		for i := range n {
			o.Weeks = append(o.Weeks, fmt.Sprintf(o.Week, i+1))
		}
	}
	if len(o.Weeks) != n {
		panic(fmt.Sprintf("project: TeamLoad %q has %d week names for %d weeks", o.Title, len(o.Weeks), n))
	}
	names := make([]string, len(weeks))
	for i, week := range weeks {
		if len(week.Loads) != n {
			panic(fmt.Sprintf("project: TeamLoad %q gives %q %d weeks, not %d", o.Title, week.Person, len(week.Loads), n))
		}
		for _, load := range week.Loads {
			if load < 0 || load > 2 || !finite(load) {
				panic(fmt.Sprintf("project: TeamLoad %q has load %v for %q", o.Title, load, week.Person))
			}
		}
		names[i] = week.Person
	}
	unique("TeamLoad", names)
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("users", o.Title, nil)
		cell := t.Space(12)
		view := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill))
		seen := view.LayoutBounds().W
		kit.Settle(view, []float32{seen}, func() []float32 { return []float32{view.LayoutBounds().W} })
		view.Children(func() {
			// TODO(mygo 1.0): .Width(max(seen, t.Space(32)+float32(n)*(cell+t.Space(1)))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			grid := ui.Column().Style(s.Width(max(seen, t.Space(32)+float32(n)*(cell+t.Space(1)))), s.Gap(t.Space(1)), s.Padding(t.Space(3)))
			grid.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
					// TODO(mygo 1.0): .Width(t.Space(26)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Width(t.Space(26)), s.NoShrink(true))
					for i, name := range o.Weeks {
						// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
						c.Key(i)
						// TODO(mygo 1.0): .MinWidth(cell) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(cell), s.Justify(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(name).Style(s.FontSize(t.Rem(0.65)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
						})
					}
				})
				for i, week := range weeks {
					c.Key(week.Person)
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center))
					kit.Stagger(grid, row, i).Children(func() {
						// TODO(mygo 1.0): .Width(t.Space(26)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(t.Space(26)), s.NoShrink(true), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							display.Avatar(week.Person, nil).Size(t.Space(6), t.Space(6)).Style(s.FontSize(t.Rem(0.5)))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(week.Person).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						})
						for j, load := range week.Loads {
							c.Key(j)
							ink, alpha := s.Palette.Accent, 0.08+0.42*float32(load)
							if load > 1 {
								ink, alpha = s.Palette.Danger, 0.3+0.2*float32(load-1)
							}
							// TODO(mygo 1.0): .MinWidth(cell) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Height(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							box := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(cell), s.Height(t.Space(8)), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Space(1)))
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
							box.Background(box.AnimateColor("bg", ink.Alpha(alpha), ui.Smooth)).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.62)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Numeric(fmt.Sprintf("%.0f%%", math.Round(load*100))).Style(s.FontSize(t.Rem(0.62)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
							})
						}
					})
				}
			})
		})
	})
	return root
}

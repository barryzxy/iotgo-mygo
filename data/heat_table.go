package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HeatTableOptions tune a HeatTable.
type HeatTableOptions struct {
	// Format prints a value; "%g" when empty.
	Format string
}

// HeatTable tints cells by value; tints animate.
func HeatTable(label string, rows, cols []string, values [][]float64, o HeatTableOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(rows) == 0 || len(cols) == 0 || len(values) != len(rows) {
		panic(fmt.Sprintf("data: HeatTable %q needs rows, columns and a value row each", label))
	}
	unique("HeatTable", label, rows)
	unique("HeatTable", label, cols)
	lo, hi := values[0][0], values[0][0]
	for _, vs := range values {
		if len(vs) != len(cols) {
			panic(fmt.Sprintf("data: HeatTable %q rows need a value per column", label))
		}
		for _, v := range vs {
			if !finite64(v) {
				panic(fmt.Sprintf("data: HeatTable %q values must be finite", label))
			}
			lo, hi = min(lo, v), max(hi, v)
		}
	}
	def(&o.Format, "%g")
	t := c.Theme()
	w := t.Space(28)
	root := frame(label)
	return root.Children(func() {
		// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Background(s.Palette.Surface), s.Padding(theme.InsetRow.Pad())).Children(func() {
			// TODO(mygo 1.0): .Width(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(w), s.NoShrink(true))
			for i, col := range cols {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(col).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)), s.Grow(1), s.Basis(0), s.TextAlign(s.Center), s.SingleLine(true))
			}
		})
		for r, name := range rows {
			c.Key(name)
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(0.5), t.Space(3)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .Width(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.Width(w), s.NoShrink(true), s.SingleLine(true))
				for i, v := range values[r] {
					c.Key(i)
					k := float32(0.5)
					if hi > lo {
						k = float32((v - lo) / (hi - lo))
					}
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					cell := ui.Box().Style(s.Grow(1), s.Basis(0), s.Align(s.Center), s.Justify(s.Center), s.Padding(t.Space(2), t.Space(1)), s.Radius(t.Radius/2))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					cell.Background(cell.AnimateColor("bg", s.Palette.Accent.Alpha(0.06+0.7*k), ui.Smooth)).
						TextColor(cell.AnimateColor("ink", t.Text.Mix(t.AccentText, unit(k > 0.5)), ui.Smooth)).
						Label(fmt.Sprintf("%s, %s", name, cols[i])).Children(func() {
						kit.Numeric(fmt.Sprintf(o.Format, v))
					})
				}
			})
		}
	})
}

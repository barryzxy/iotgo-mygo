package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChoiceMatrix is radio rows across shared columns; -1 unanswered.
func ChoiceMatrix(rows, columns []string, selected *[]int) ui.Element {
	c := ui.Current()
	distinct("ChoiceMatrix", rows)
	distinct("ChoiceMatrix", columns)
	if selected == nil || len(*selected) != len(rows) {
		panic("choice: ChoiceMatrix needs one answer per row")
	}
	for _, v := range *selected {
		if v < -1 || v >= len(columns) {
			panic("choice: ChoiceMatrix answer out of range")
		}
	}
	t := c.Theme()
	cell := t.Space(22)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(1)).Dividers(s.Rule{Width: 1, Color: s.Palette.Border})
	return root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Padding(t.Space(2), 0)).Children(func() {
			ui.Spacer()
			for _, col := range columns {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(col)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(cell) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(col).Style(s.FontSize(t.Rem(0.85)), s.Width(cell), s.TextAlign(s.Center))
			}
		})
		for r, name := range rows {
			c.Key(name)
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Padding(t.Space(1), 0)).Children(func() {
				ui.Text(name).Style(s.Grow(1))
				v := (*selected)[r]
				changed := false
				ui.RadioGroup(func() {
					for i, col := range columns {
						c.Key(col)
						// TODO(mygo 1.0): ui.RadioBase takes a signal in 1.0, not a pointer: keep v in a *ui.Signal and pass it
						// TODO(mygo 1.0): .Width(cell) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Height(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						b := ui.RadioBase(&v, i).Label(col).Style(s.Width(cell), s.Height(t.Space(8)), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius))
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						if b.Hovered() {
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							b.Background(s.Palette.SurfaceHover)
						}
						b.Children(func() { dot(b, v == i) })
						changed = kit.Changed(b, sound.Select) || changed
					}
				}).Label(name).Style(s.Direction(s.Horizontal))
				if changed {
					(*selected)[r] = v
					root.SetChanged()
					kit.Log("ChoiceMatrix", "answered", "row", r, "column", v)
				}
			})
		}
	})
}

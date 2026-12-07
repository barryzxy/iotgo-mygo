package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MatrixOptions tune a Matrix.
type MatrixOptions struct {
	// Mark names a check; it takes the row and column.
	Mark string
}

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
// Matrix marks row and column pairs with checks.
func Matrix(label string, rows, cols []string, marks *ui.Selection[[2]int], o MatrixOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(rows) == 0 || len(cols) == 0 || marks == nil {
		panic(fmt.Sprintf("data: Matrix %q needs rows, columns and marks", label))
	}
	unique("Matrix", label, rows)
	unique("Matrix", label, cols)
	def(&o.Mark, "%s, %s")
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
			// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			hovered(false).Style(s.Width(s.Fill), s.Padding(theme.InsetRow.Pad()), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .Width(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.Width(w), s.NoShrink(true), s.SingleLine(true))
				for i, col := range cols {
					c.Key(i)
					ui.Row().Style(s.Grow(1), s.Basis(0), s.Justify(s.Center)).Children(func() {
						on := marks.Has([2]int{r, i})
						// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
						if checkbox(fmt.Sprintf(o.Mark, name, col), &on, false).Changed() {
							toggle(marks, [2]int{r, i})
							root.SetChanged()
							sound.Play(sound.Toggle)
							kit.Log("Matrix", "marked", "row", r, "column", i, "on", on)
						}
					})
				}
			})
		}
	})
}

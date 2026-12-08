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

// Matrix marks row and column pairs with checks.
func Matrix(label string, rows, cols []string, marks *ui.Set[[2]int], o MatrixOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(rows) == 0 || len(cols) == 0 || marks == nil {
		panic(fmt.Sprintf("data: Matrix %q needs rows, columns and marks", label))
	}
	unique("Matrix", label, rows)
	unique("Matrix", label, cols)
	def(&o.Mark, "%s, %s")
	t := ui.Untrack(c.Theme)
	w := t.Space(28)
	root := frame(label)
	return root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Background(s.Palette.Surface), s.Padding(theme.InsetRow.Pad())).Children(func() {
			ui.Box().Style(s.Width(w), s.NoShrink(true))
			for i, col := range cols {
				kit.Muted(col).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)), s.Grow(1), s.Basis(0), s.TextAlign(s.Center), s.SingleLine(true)).Key(i)
			}
		})
		for r, name := range rows {
			hovered(nil).Style(s.Width(s.Fill), s.Padding(theme.InsetRow.Pad()), s.Align(s.Center)).Children(func() {
				ui.Text(name).Style(s.Width(w), s.NoShrink(true), s.SingleLine(true))
				for i, col := range cols {
					ui.Row().Style(s.Grow(1), s.Basis(0), s.Justify(s.Center)).Children(func() {
						at := [2]int{r, i}
						on := mirror(func() bool { return marks.Has(at) })
						triBox(fmt.Sprintf(o.Mark, name, col), on, nil).OnChange(func() {
							mark(marks, at, on)
							root.SetChanged()
							sound.Play(sound.Toggle)
							kit.Log("Matrix", "marked", "row", r, "column", i, "on", on.Get())
						})
					}).Key(i)
				}
			}).Key(name)
		}
	})
}

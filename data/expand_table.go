package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ExpandTableOptions tune an ExpandTable.
type ExpandTableOptions struct {
	// Expand names an arrow; it takes the row.
	Expand string
	// Height scrolls the rows within it; zero shows them all.
	Height float32
}

// ExpandTable rows open a springing detail row.
func ExpandTable(label string, cols []Column, n int, open *ui.Selection[int], cell func(row, col int), detail func(row int), o ExpandTableOptions) ui.Element {
	c := ui.Current()
	columns("ExpandTable", label, cols)
	if n < 0 || open == nil || cell == nil || detail == nil {
		panic(fmt.Sprintf("data: ExpandTable %q needs a row count, open rows, cells and details", label))
	}
	def(&o.Expand, "Details for row %d")
	t := c.Theme()
	root := frame(label)
	list := ui.NewSignal(ui.ListState{})
	root.Children(func() {
		head(root, "ExpandTable", cols, nil, func() {
			ui.Box().Style(s.Width(t.Space(6)), s.NoShrink(true))
		})
		body(root, list, n, o.Height, func(i int) {
			shown := open.Has(i)
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				line(hovered(false), cols, func() {
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Expand, i+1)).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius))).Expanded(shown)
					b.Children(func() { chevron(shown) })
					b.OnClick(func() {
						toggle(open, i)
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("ExpandTable", "toggled", "index", i, "open", !shown)
					})
				}, func(col int) { cell(i, col) })
				if shown {
					ui.Column().Key("detail").Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Padding(t.Space(3), t.Space(3), t.Space(3), t.Space(12)), s.Background(s.Palette.
						Surface)).Transition(spring).Children(func() { detail(i) })
				}
			})
		})
	})
	return root
}

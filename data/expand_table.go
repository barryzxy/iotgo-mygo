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
func ExpandTable(label string, cols []Column, n int, open *ui.Set[int], cell func(row, col int), detail func(row int), o ExpandTableOptions) ui.Element {
	c := ui.Current()
	columns("ExpandTable", label, cols)
	if n < 0 || open == nil || cell == nil || detail == nil {
		panic(fmt.Sprintf("data: ExpandTable %q needs a row count, open rows, cells and details", label))
	}
	def(&o.Expand, "Details for row %d")
	t := ui.Untrack(c.Theme)
	root := frame(label)
	root.Children(func() {
		head(root, "ExpandTable", cols, nil, func() {
			ui.Box().Style(s.Width(t.Space(6)), s.NoShrink(true))
		})
		body(root, n, o.Height, picks{}, func(i int) {
			// The row reads the set as it paints, and the detail is shown by
			// the same reading: a view assembled once would freeze both.
			shown := func() bool { return open.Has(i) }
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				line(hovered(nil), cols, func() {
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Expand, i+1)).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius))).Expanded(shown)
					b.Children(func() { chevron(shown) })
					b.OnClick(func() {
						was := shown()
						toggle(open, i)
						sound.Play(sound.Toggle)
						kit.Log("ExpandTable", "toggled", "index", i, "open", !was)
					})
				}, func(col int) { cell(i, col) })
				// The detail springs in and collapses out: Show makes it while
				// the row is open, and folds carries the height of the rows
				// under it rather than cutting them off.
				ui.Show(shown, func() {
					ui.Column().Key("detail").Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Padding(t.Space(3), t.Space(3), t.Space(3), t.Space(12)), s.Background(s.Palette.
						Surface)).Style(folds).Children(func() { detail(i) })
				})
			})
		})
	})
	return root
}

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

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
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
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	list := ui.Local(root, "list", func() ui.ListState { return ui.ListState{} })
	root.Children(func() {
		head(root, "ExpandTable", cols, nil, func() {
			// TODO(mygo 1.0): .Width(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if shown {
					// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
					ui.Column().Key("detail").Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Padding(t.Space(3), t.Space(3), t.Space(3), t.Space(12)), s.Background(s.Palette.
						Surface)).Transition(spring).Children(func() { detail(i) })
				}
			})
		})
	})
	return root
}

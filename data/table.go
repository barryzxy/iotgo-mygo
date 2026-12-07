package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Column is a table column; zero Width shares.
type Column struct {
	Title string
	Width float32
	// End aligns cells to the end.
	End bool
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
// TableOptions tune a Table.
type TableOptions struct {
	// Empty shows while there are no rows.
	Empty string
	// Height scrolls the rows within it; zero shows them all.
	Height float32
	// State keeps the choice and the offset outside the frame, e.g. across
	// routes. Its Selected is the chosen row, Label names it for the keyboard.
	State *ui.ListState
	// Fill virtualizes rows into the room the table is given. Height wins.
	Fill bool
	// Picked reports the row chosen in this frame.
	Picked func(row int)
	// Submitted reports Enter or a double click on the chosen row.
	Submitted func(row int)
}

// Table sorts on header clicks; caller orders rows.
func Table(label string, cols []Column, n int, sort *ui.SortOrder, cell func(row, col int), o TableOptions) ui.Element {
	c := ui.Current()
	columns("Table", label, cols)
	if n < 0 || cell == nil {
		panic(fmt.Sprintf("data: Table %q needs a row count and cells", label))
	}
	def(&o.Empty, "No rows")
	t := c.Theme()
	root := frame(label)
	list := o.State
	if list == nil {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
		list = ui.Local(root, "list", func() ui.ListState { return ui.ListState{} })
	}
	row := func(i int) {
		line(hovered(false), cols, nil, func(col int) { cell(i, col) })
	}
	if o.Fill && o.Height == 0 {
		// A list needs a box to scroll in, so the table takes its share
		// of the room rather than the height its rows happen to need.
		// TODO(mygo 1.0): .MinHeight is an attribute now: put s.MinHeight(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
		root.Style(s.Grow(1)).Style(s.MinHeight(0))
	}
	root.Children(func() {
		head(root, "Table", cols, sort, nil)
		var rows ui.Element
		if o.Fill && o.Height == 0 {
			// The rows come and go as the box scrolls, rather than every one of
			// them being built at once.
			rows = ui.List(list, n, row).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		} else {
			rows = body(root, list, n, o.Height, row)
		}
		picks(rows, root, list, o)
		if n == 0 {
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Empty).Style(s.Padding(t.Space(3)))
		}
	})
	return root
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
// picks turns the list's notices into the options' callbacks. A table that
// shows every row has no list to ask, so it reports nothing.
func picks(rows, root ui.Element, list *ui.ListState, o TableOptions) {
	if o.Picked == nil && o.Submitted == nil || list.Selected == nil {
		return
	}
	rows.OnChange(func() {
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("Table", "chose", "index", *list.Selected)
		if o.Picked != nil {
			o.Picked(*list.Selected)
		}
	})
	if rows.Submitted() && o.Submitted != nil {
		o.Submitted(*list.Selected)
	}
}

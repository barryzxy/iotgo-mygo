package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// Column is a table column; zero Width shares.
type Column struct {
	Title string
	Width float32
	// End aligns cells to the end.
	End bool
}

// DataTableOptions tune a DataTable.
type DataTableOptions struct {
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

// DataTable sorts on header clicks; caller orders rows.
func DataTable(c *ui.Context, label string, cols []Column, n int, sort *ui.SortOrder, cell func(row, col int), o DataTableOptions) ui.Element {
	columns("DataTable", label, cols)
	if n < 0 || cell == nil {
		panic(fmt.Sprintf("data: DataTable %q needs a row count and cells", label))
	}
	def(&o.Empty, "No rows")
	t := c.Theme()
	root := frame(c, label)
	list := o.State
	if list == nil {
		list = ui.Local(root, "list", func() ui.ListState { return ui.ListState{} })
	}
	row := func(i int) {
		line(c, hovered(c, false), cols, nil, func(col int) { cell(i, col) })
	}
	if o.Fill && o.Height == 0 {
		// A list needs a box to scroll in, so the table takes its share
		// of the room rather than the height its rows happen to need.
		root.Grow(1).MinHeight(0)
	}
	root.Children(func() {
		head(c, root, "DataTable", cols, sort, nil)
		var rows ui.Element
		if o.Fill && o.Height == 0 {
			// The rows come and go as the box scrolls, rather than every one of
			// them being built at once.
			rows = ui.List(c, list, n, row).FillWidth().Grow(1).MinHeight(0)
		} else {
			rows = body(c, root, list, n, o.Height, row)
		}
		picks(rows, root, list, o)
		if n == 0 {
			kit.Muted(c, o.Empty).Padding(t.Space(3))
		}
	})
	return root
}

// picks turns the list's notices into the options' callbacks. A table that
// shows every row has no list to ask, so it reports nothing.
func picks(rows, root ui.Element, list *ui.ListState, o DataTableOptions) {
	if o.Picked == nil && o.Submitted == nil || list.Selected == nil {
		return
	}
	if rows.Changed() {
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("DataTable", "chose", "index", *list.Selected)
		if o.Picked != nil {
			o.Picked(*list.Selected)
		}
	}
	if rows.Submitted() && o.Submitted != nil {
		o.Submitted(*list.Selected)
	}
}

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

// TableOptions tune a Table.
type TableOptions struct {
	// Empty shows while there are no rows.
	Empty string
	// Height scrolls the rows within it; zero shows them all.
	Height float32
	// Chosen is the chosen row, -1 for none: the scroll box keeps the
	// arrow keys on it and the caller keeps it across frames. The view
	// follows it both ways, so a row chosen by the user lands here and
	// a row the app picks lights up.
	Chosen *int
	// Fill virtualizes rows into the room the table is given. Height wins.
	Fill bool
	// Picked reports the row chosen.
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
	t := ui.Untrack(c.Theme)
	root := frame(label)
	var chosen *ui.Signal[int]
	if o.Chosen != nil {
		chosen = host(o.Chosen)
	}
	sized := o.Fill && o.Height == 0 || o.Height > 0
	row := func(i int) {
		// A scroll box paints the chosen row itself; a table showing every
		// row has no list to ask, so its rows carry the choice instead.
		var lit func() bool
		if chosen != nil && !sized {
			lit = func() bool { return chosen.Get() == i }
		}
		r := line(hovered(lit), cols, nil, func(col int) { cell(i, col) })
		if chosen != nil && !sized {
			r.OnClick(func() { chosen.Set(i) })
		}
	}
	if sized {
		// A list needs a box to scroll in, so the table takes its share
		// of the room rather than the height its rows happen to need.
		root.Style(s.Grow(1), s.MinHeight(0))
	}
	root.Children(func() {
		head(root, "Table", cols, sort, nil)
		p := picks{chosen: chosen, activate: o.Submitted}
		h := o.Height
		if o.Fill && o.Height == 0 {
			// The rows come and go as the box scrolls, rather than every one of
			// them being built at once.
			h = -1
		}
		body(root, n, h, p, row)
		if chosen != nil && o.Picked != nil {
			ui.Watch(chosen.Get, func(v, was int) {
				if v == was || !valid(v, n) {
					return
				}
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("Table", "chose", "index", v)
				o.Picked(v)
			})
		}
		if n == 0 {
			kit.Muted(o.Empty).Style(s.Padding(t.Space(3)))
		}
	})
	return root
}

// picks is what a scrolled list's rows tell the component: the row chosen,
// and the row activated by Enter or a double click.
type picks struct {
	chosen   *ui.Signal[int]
	activate func(row int)
}

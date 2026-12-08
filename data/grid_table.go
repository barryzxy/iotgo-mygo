package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GridTableOptions tune a GridTable.
type GridTableOptions struct {
	// Empty shows under the header while there are no rows.
	Empty string
	// Fill takes the room the table is offered rather than the height its
	// rows happen to need, so the rows have a box to scroll in.
	Fill bool
	// Sort is the order the header writes when clicked, and the one the
	// caller may set itself: both sides meet in this field.
	Sort *ui.SortOrder
	// Chosen is the row the table stands on, or -1 while it has none.
	Chosen *int
	// Picked reports the row chosen by the user.
	Picked func(row int)
	// Sorted reports the header the rows now follow.
	Sorted func()
	// Submitted reports Enter or a double click on the chosen row.
	Submitted func(row int)
}

// GridTable is the data grid: the kernel's ui.Table in the library's frame.
// Where Table lays every row out by hand, GridTable hands the rows to the
// kernel, so only the ones in view are built, columns wider than the table
// scroll sideways, and the user resizes one by its header's edge and moves it
// by the header itself. The grid is in those columns, not in GridView's tiles.
//
// The columns are the kernel's, so each keeps its ID (its Title without one),
// its alignment and the width and place the user gave it. Two columns sharing
// an ID would share one drawer for both, which is why headings refuses them.
// cell draws a cell, its font and color included, and is handed the column as
// it was declared rather than as it now stands.
//
// Sort and Chosen are the table's, kept outside the frame as a Table's are: a
// click writes the order into Sort, named by that column's ID, and the row
// into Chosen. Ordering the rows stays the caller's, since the table only
// names the column chosen. Call a GridTable through c.Key when the rows belong
// to something else now — another connection, another page — so its scroll
// starts afresh with them.
//
// Changed reports a new order, a new choice, and the width or place the user
// gave a column, so an app that saves a table's shape has one notice to
// answer rather than three.
func GridTable(label string, cols []ui.TableColumn, n int, cell func(row, col int), o GridTableOptions) ui.Element {
	c := ui.Current()
	headings("GridTable", label, cols)
	if n < 0 || cell == nil {
		panic(fmt.Sprintf("data: GridTable %q needs a row count and cells", label))
	}
	def(&o.Empty, "No rows")
	t := ui.Untrack(c.Theme)
	root := frame(label)
	filled := o.Fill && n > 0
	if filled {
		// The frame takes its share of the room rather than the height its
		// rows happen to need, so its border ends where the page does.
		root.Style(style.Grow(1), style.MinHeight(0))
	}
	var sort *ui.Signal[ui.SortOrder]
	if o.Sort != nil {
		sort = host(o.Sort)
	}
	var chosen *ui.Signal[int]
	if o.Chosen != nil {
		chosen = host(o.Chosen)
	}
	root.Children(func() {
		list := ui.Table(index(n), func(i int) int { return i }, cols, func(i int, col int) { cell(i, col) })
		if filled {
			list.Style(style.Grow(1), style.MinHeight(0))
		}
		if sort != nil {
			list.Sort(sort)
		}
		if chosen != nil {
			list.Select(chosen)
		}
		if chosen != nil && o.Submitted != nil {
			list.OnActivate(func(i int) { o.Submitted(i) })
		}
		if n == 0 {
			kit.Muted(o.Empty).Style(style.Padding(t.Space(3)))
		}
		// What the header wrote is read back from the signal rather than
		// caught in the act, so an order the caller set itself is heard the
		// same as one the user clicked. The first read is the table being
		// made under the order it already has: a Watch reports it with a
		// zero for what came before, which is no news to anyone.
		if sort != nil {
			fresh := true
			ui.Watch(sort.Get, func(v, was ui.SortOrder) {
				if fresh {
					fresh = false
					return
				}
				if v == was {
					return
				}
				sound.Play(sound.Tick)
				kit.Log("GridTable", "sorted", "order", turned(v))
				root.SetChanged()
				if o.Sorted != nil {
					o.Sorted()
				}
			})
		}
		if chosen != nil {
			fresh := true
			ui.Watch(chosen.Get, func(v, was int) {
				if fresh {
					fresh = false
					return
				}
				if v == was || !valid(v, n) {
					return
				}
				sound.Play(sound.Select)
				kit.Log("GridTable", "chose", "index", v)
				root.SetChanged()
				if o.Picked != nil {
					o.Picked(v)
				}
			})
		}
		// The kernel also changes what the user resized or moved, which reads
		// as a change of the table rather than of the choice or the order.
		list.OnChange(func() { root.SetChanged() })
	})
	return root
}

// headings checks a grid table's columns: the kernel draws their titles,
// sizes them, and files the place the user gave them, all by ID.
func headings(component, label string, cols []ui.TableColumn) {
	if label == "" || len(cols) == 0 {
		panic(fmt.Sprintf("data: %s %q needs columns", component, label))
	}
	seen := map[string]bool{}
	for _, col := range cols {
		if col.Title == "" || col.Width < 0 || col.MinWidth < 0 || col.MaxWidth < 0 ||
			!finite(col.Width) || !finite(col.MinWidth) || !finite(col.MaxWidth) {
			panic(fmt.Sprintf("data: %s %q columns need titles and finite widths", component, label))
		}
		id := col.ID
		if id == "" {
			id = col.Title
		}
		if seen[id] {
			panic(fmt.Sprintf("data: %s %q columns keep their width, place and order by ID, so two cannot share one", component, label))
		}
		seen[id] = true
	}
}

// turned names one column's place in the order: its ID, and which way.
func turned(o ui.SortOrder) string {
	if o.Column == "" {
		return ""
	}
	if o.Descending {
		return o.Column + "^"
	}
	return o.Column + "v"
}

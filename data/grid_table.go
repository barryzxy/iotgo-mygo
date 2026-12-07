package data

import (
	"fmt"
	"strings"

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
	// Picked reports the row chosen in this frame.
	Picked func(row int)
	// Sorted reports the header the rows now follow.
	Sorted func()
	// Submitted reports Enter or a double click on the chosen row.
	Submitted func(row int)
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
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
// state is the table's, kept outside the frame as a Table's is. Its Selected
// is the chosen row; its Sort, or SortBy, is what clicking a header writes,
// named by that column's ID. GridTable hears either: a new order costs a tick
// and Sorted, a new choice a select and Picked. Ordering the rows stays the
// caller's, since the table only names the column chosen. Call a GridTable
// through c.Key when the rows belong to something else now - another
// connection, another page - so its scroll starts afresh with them.
//
// Changed reports a new order, a new choice, and the width or place the user
// gave a column, so an app that saves a table's shape has one notice to
// answer rather than three.
func GridTable(label string, state *ui.ListState, cols []ui.TableColumn, n int, cell func(row, col int), o GridTableOptions) ui.Element {
	c := ui.Current()
	headings("GridTable", label, cols)
	if n < 0 || cell == nil {
		panic(fmt.Sprintf("data: GridTable %q needs a row count and cells", label))
	}
	def(&o.Empty, "No rows")
	t := c.Theme()
	root := frame(label)
	order, row := weigh(state), chosen(state)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	weighed, lit := ui.Local(root, "weighed", func() string { return order }), ui.Local(root, "lit", func() int { return row })
	filled := o.Fill && n > 0
	if filled {
		// The frame takes its share of the room rather than the height its
		// rows happen to need, so its border ends where the page does.
		// TODO(mygo 1.0): .MinHeight is an attribute now: put s.MinHeight(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
		root.Grow(1).MinHeight(0)
	}
	root.Children(func() {
		list := ui.Table(state, cols, n, cell)
		if filled {
			// TODO(mygo 1.0): .MinHeight is an attribute now: put s.MinHeight(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
			list.Style(style.Grow(1)).Style(style.MinHeight(0))
		}
		if n == 0 {
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Empty).Style(style.Padding(t.Space(3)))
		}
		// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
		if list.Submitted() && row >= 0 && o.Submitted != nil {
			o.Submitted(row)
		}
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		list.OnChange(func() {
			root.SetChanged()
		})
		// What the header last chose is read back rather than caught in the
		// act, so an order the caller set itself is heard the same as one the
		// user clicked.
		if order != *weighed {
			*weighed = order
			sound.Play(sound.Tick)
			kit.Log("GridTable", "sorted", "order", order)
			root.SetChanged()
			if o.Sorted != nil {
				o.Sorted()
			}
		}
		if row != *lit {
			*lit = row
			if row >= 0 {
				sound.Play(sound.Select)
				kit.Log("GridTable", "chose", "index", row)
				root.SetChanged()
				if o.Picked != nil {
					o.Picked(row)
				}
			}
		}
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

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
// weigh names the order a table's rows follow, so a change is heard.
// SortBy is the kernel's when both it and Sort are set, keeping Sort its first.
func weigh(s *ui.ListState) string {
	if s == nil {
		return ""
	}
	var b strings.Builder
	if s.SortBy != nil {
		for _, o := range *s.SortBy {
			b.WriteString(turned(o))
		}
		return b.String()
	}
	if s.Sort != nil {
		return turned(*s.Sort)
	}
	return ""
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

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
// chosen is a table's chosen row, or -1 while it has none.
func chosen(s *ui.ListState) int {
	if s == nil || s.Selected == nil {
		return -1
	}
	return *s.Selected
}

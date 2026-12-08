package data

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// caught is what a render threw, or "" while it said nothing.
func caught(fn func()) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = fmt.Sprint(r)
		}
	}()
	fn()
	return s
}

// weighed orders rows by an order's column, as an app does when the table
// reports one: the component names the column and the app sorts.
func weighed(rows [][]string, o ui.SortOrder) [][]string {
	out := slices.Clone(rows)
	slices.SortStableFunc(out, func(a, b []string) int {
		n := 0
		switch o.Column {
		case "name":
			n = compare(a[0], b[0])
		case "size":
			n = compare(a[1], b[1])
		}
		if o.Descending {
			return -n
		}
		return n
	})
	return out
}

// TestGridTableWeighsByColumnID is why a grid table takes the kernel's
// columns: a header click names the column by its ID, which is what the app
// weighs its rows by, and not by the heading's text.
func TestGridTableWeighsByColumnID(t *testing.T) {
	cols := []ui.TableColumn{
		{Title: "Name", ID: "name", Sortable: true},
		{Title: "Size", ID: "size", Width: 60, Sortable: true},
	}
	files := [][]string{{"alpha", "3"}, {"beta", "1"}, {"gamma", "2"}}
	sort, sorted, changed := ui.SortOrder{}, 0, 0
	// The rows follow the order the table reports. A view is made
	// once in 1.0, so the app keeps the order it was told in a signal
	// and shows the table again under it.
	order := ui.NewSignal(ui.SortOrder{})
	tt := ui.NewTester(func() {
		ui.DynamicOn(order.Get, func(o ui.SortOrder) {
			sort = o
			rows := weighed(files, o)
			GridTable("Files", cols, len(rows), func(r, col int) {
				ui.Text(rows[r][col])
			}, GridTableOptions{Sort: &sort, Sorted: func() {
				sorted++
				order.Set(sort)
			}}).OnChange(func() { changed++ })
		})
	}, 500, 300)
	settles(t, tt, "rows")
	if changed != 0 {
		t.Fatalf("an untouched table reported %d changes", changed)
	}
	before := baseline()
	click(t, tt, "Size")
	if sort != (ui.SortOrder{Column: "size"}) {
		t.Fatalf("a header click left the order %+v, want size ascending", sort)
	}
	settles(t, tt, "sorted")
	if a, g := find(t, tt, "alpha"), find(t, tt, "gamma"); a.Y < g.Y {
		t.Errorf("ascending size left alpha above gamma")
	}
	click(t, tt, "Size")
	if !sort.Descending {
		t.Fatalf("a second click left the order %+v, want size descending", sort)
	}
	settles(t, tt, "turned")
	if g, a := find(t, tt, "gamma"), find(t, tt, "alpha"); g.Y < a.Y {
		t.Errorf("descending size left gamma above alpha")
	}
	if sorted != 2 {
		t.Errorf("Sorted ran %d times, want twice", sorted)
	}
	cues(t, before, sound.Tick, sound.Tick)
	// The frame keeps reporting what the kernel's table reported, and more of
	// it than the two orders: the caller can save the layout from the same
	// notice. Untouched, it says nothing.
	if changed < sorted {
		t.Errorf("Changed ran %d times, want at least the %d orders heard", changed, sorted)
	}
	// A header dragged sideways moves its column, which is the table's own news
	// rather than an order or a choice: the frame passes it on, and says
	// nothing else about it.
	heard, moved := baseline(), changed
	r := find(t, tt, "Name")
	tt.PressButton(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0, 1)
	for i := 1; i <= 8; i++ {
		tt.MoveTo(ui.Point{X: r.X + r.W/2 + 5*float32(i), Y: r.Y + r.H/2})
		tt.Advance(16 * time.Millisecond)
	}
	tt.ReleaseButton(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + r.H/2}, 0)
	tt.Frame()
	if moved == changed {
		t.Errorf("a column dragged past another left the frame silent")
	}
	if sorted != 2 || sort != (ui.SortOrder{Column: "size", Descending: true}) {
		t.Errorf("dragging a header left the order %+v, Sorted %d", sort, sorted)
	}
	settles(t, tt, "moved")
	cues(t, heard)
}

// TestGridTableSortable keeps the kernel's honesty about headings: one that
// sorts tells a screen reader it does, once the rows follow it, and one that
// does not is plain text.
func TestGridTableSortable(t *testing.T) {
	cols := []ui.TableColumn{{Title: "Name", ID: "name", Sortable: true}, {Title: "Note", ID: "note"}}
	sort := ui.SortOrder{}
	order := ui.NewSignal(ui.SortOrder{})
	tt := ui.NewTester(func() {
		ui.DynamicOn(order.Get, func(o ui.SortOrder) {
			sort = o
			GridTable("Files", cols, 1, func(r, col int) { ui.Text("Ada") }, GridTableOptions{Sort: &sort, Sorted: func() { order.Set(sort) }})
		})
	}, 500, 300)
	settles(t, tt, "rows")
	if a, ok := tt.AccessByRole(ui.RoleColumnHeader, "Note"); !ok || a.Sort != ui.SortNone {
		t.Errorf("an unsortable heading reported sort %v, ok %v", a.Sort, ok)
	}
	click(t, tt, "Name")
	settles(t, tt, "sorted")
	if a, ok := tt.AccessByRole(ui.RoleColumnHeader, "Name"); !ok || a.Sort != ui.SortAscending {
		t.Errorf("the heading the rows follow reported sort %v, ok %v", a.Sort, ok)
	}
}

// TestGridTableFrame is the frame's own: the table stays the kernel's to
// be measured and scrolled in, and is named by the label the app gives it.
func TestGridTableFrame(t *testing.T) {
	cols := []ui.TableColumn{{Title: "Name", ID: "name"}}
	tt := ui.NewTester(func() {
		GridTable("Files", cols, 0, func(int, int) {}, GridTableOptions{})
	}, 400, 200)
	settles(t, tt, "empty")
	if !tt.HasText("No rows") {
		t.Errorf("empty %q, want the default line", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Files"); !ok {
		t.Errorf("no frame named Files")
	}
	if _, ok := tt.AccessByRole(ui.RoleTable, ""); !ok {
		t.Errorf("no table inside the frame")
	}
	// The room a table is given is its own: rows scroll inside it instead of
	// pushing the toolbar off the page.
	rows := make([][]string, 500)
	for i := range rows {
		rows[i] = []string{strconv.Itoa(i)}
	}
	filled := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			// A toolbar above: the table gets the room left, which is the
			// only box its rows can scroll in.
			ui.Text("Toolbar").Style(style.NoShrink(true))
			GridTable("Rows", cols, len(rows), func(r, col int) {
				ui.Text(rows[r][col])
			}, GridTableOptions{Fill: true})
		})
	}, 400, 300)
	settles(t, filled, "windowed")
	if !filled.HasText("0") {
		t.Errorf("windowed %q, want the first rows", filled.Texts())
	}
	if filled.HasText("499") {
		t.Errorf("every row was built")
	}
	// Two rows are no tall table, but the room it was offered is its own:
	// the frame ends where the page does, rather than under the last row.
	room := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Text("Toolbar").Style(style.NoShrink(true))
			GridTable("Few", cols, 2, func(r, col int) {
				ui.Text(rows[r][col])
			}, GridTableOptions{Fill: true})
		})
	}, 400, 300)
	settles(t, room, "room")
	if a, ok := room.AccessByRole(ui.RoleGroup, "Few"); !ok || a.Bounds.H < 200 {
		t.Errorf("the framed table took %v DIP of the room it was offered, ok %v", a.Bounds.H, ok)
	}
	panics(t, "no columns", func() {
		render(func() {
			GridTable("x", nil, 0, func(int, int) {}, GridTableOptions{})
		})
	})
	// Two columns sharing an ID would share the width, the place and the order
	// the user gave one of them. The kernel notices twins as two elements under
	// one parent, which is not what an app should have to read, so the
	// component names the columns' IDs first.
	twins := []ui.TableColumn{{Title: "A"}, {Title: "B", ID: "A"}}
	if got := caught(func() {
		render(func() {
			GridTable("x", twins, 0, func(int, int) {}, GridTableOptions{})
		})
	}); !strings.Contains(got, "by ID") {
		t.Errorf("twin columns: %q, want the complaint about their ID", got)
	}
}

// TestGridTablePicks is the other half of a grid table's voice: rows are
// chosen as a list's, and a choice that did not move is a double click.
func TestGridTablePicks(t *testing.T) {
	cols := []ui.TableColumn{{Title: "Name", ID: "name"}, {Title: "Size", ID: "size", Width: 60}}
	files := [][]string{{"alpha", "3"}, {"beta", "1"}, {"gamma", "2"}}
	choice, picked, submitted := -1, 0, 0
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			GridTable("Files", cols, len(files), func(r, col int) {
				ui.Text(files[r][col])
			}, GridTableOptions{Fill: true, Chosen: &choice, Picked: func(int) { picked++ },
				Submitted: func(int) { submitted++ }})
		})
	}, 500, 300)
	settles(t, tt, "rows")
	before := baseline()
	click(t, tt, "beta")
	if choice != 1 || picked != 1 {
		t.Fatalf("click: row %d, picked %d", choice, picked)
	}
	settles(t, tt, "chosen")
	cues(t, before, sound.Select)
	// Enter on the chosen row submits it, the click having left the focus
	// with the table.
	before = baseline()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if submitted != 1 || picked != 1 {
		t.Fatalf("Enter: submitted %d, picked %d", submitted, picked)
	}
	cues(t, before)
	// The same row twice is a double click, which submits as Enter does and
	// reports no choice that never moved. The tester counts the presses of
	// a double click itself; two presses a frame apart are two single ones.
	before = baseline()
	r := find(t, tt, "beta")
	tt.PressButton(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0, 2)
	tt.ReleaseButton(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.Frame()
	if submitted != 2 || picked != 1 {
		t.Fatalf("double click: submitted %d, picked %d", submitted, picked)
	}
	cues(t, before)
}

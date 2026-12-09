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

// caught 返回 render 抛出的内容，无则 ""。
func caught(fn func()) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = fmt.Sprint(r)
		}
	}()
	fn()
	return s
}

// weighed 按排序列重排行，模拟表报告排序后应用排序。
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

// TestGridTableWeighsByColumnID 说明 GridTable 用内核列：
// 表头点击按 ID 排序，应用按 ID 而非标题文案排序。
func TestGridTableWeighsByColumnID(t *testing.T) {
	cols := []ui.TableColumn{
		{Title: "Name", ID: "name", Sortable: true},
		{Title: "Size", ID: "size", Width: 60, Sortable: true},
	}
	files := [][]string{{"alpha", "3"}, {"beta", "1"}, {"gamma", "2"}}
	sort, sorted, changed := ui.SortOrder{}, 0, 0
	// 行序跟表报告的排序。1.0 视图只建一次，应用用 signal
	// 存排序并在其下重挂表展示。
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
	// frame 持续报告内核表的变化，不止排序两次；
	// 调用方可从同一 OnChange 保存布局。未动则沉默。
	if changed < sorted {
		t.Errorf("Changed ran %d times, want at least the %d orders heard", changed, sorted)
	}
	// 横拖表头移列，属表自身事件而非排序/选中；
	// frame 转发且不多言。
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

// TestGridTableSortable 检查可排序表头的无障碍：可排序声明排序态，
// 不可排序为纯文本。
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

// TestGridTableFrame 检查 frame：表仍由内核测量滚动，
// 名称来自应用 label。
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
	// 表分得的空间归己：行在内滚动，不把工具条挤出页面。
	rows := make([][]string, 500)
	for i := range rows {
		rows[i] = []string{strconv.Itoa(i)}
	}
	filled := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			// 上方工具条占一行；表吃剩余高度，行仅能在此滚动。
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
	// 两行不算高表，但分得的空间仍吃满页面底，而非随行高截止。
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
	// 重复 ID 会共用宽、位与排序。内核会把双子当同父两元素，
	// 故组件先校验列 ID 唯一。
	twins := []ui.TableColumn{{Title: "A"}, {Title: "B", ID: "A"}}
	if got := caught(func() {
		render(func() {
			GridTable("x", twins, 0, func(int, int) {}, GridTableOptions{})
		})
	}); !strings.Contains(got, "by ID") {
		t.Errorf("twin columns: %q, want the complaint about their ID", got)
	}
}

// TestGridTablePicks 检查选行：同列表选中，双击等同提交。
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
	// 在选中行按 Enter 提交；点击后焦点仍在表上。
	before = baseline()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if submitted != 1 || picked != 1 {
		t.Fatalf("Enter: submitted %d, picked %d", submitted, picked)
	}
	cues(t, before)
	// 同一行连点两次为双击，等同 Enter 提交且不重复 Picked。
	// Tester 自计双击；隔帧两击算两次单击。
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

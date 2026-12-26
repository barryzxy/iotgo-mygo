package data

import (
	"math"
	"slices"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var people = [][]string{{"Ada", "36"}, {"Grace", "45"}, {"Linus", "28"}}

func TestDataTable(t *testing.T) {
	cols := []Column{{Title: "Name"}, {Title: "Age", Width: 60, End: true}}
	// The header writes the order the table is handed and reports it
	// as a change; the test keeps it in a signal so the rows are laid
	// out again in that order, since 1.0 builds a view once.
	order := ui.NewSignal(ui.SortOrder{})
	sort, changed := ui.SortOrder{}, 0
	tt := uitest.Open(t, func() {
		ui.DynamicOn(order.Get, func(o ui.SortOrder) {
			sort = o
			rows := slices.Clone(people)
			slices.SortFunc(rows, func(a, b []string) int {
				if sort.Descending {
					a, b = b, a
				}
				if sort.Column == "Name" {
					return compare(a[0], b[0])
				}
				return 0
			})
			Table("People", cols, len(rows), &sort, func(r, col int) { ui.Text(rows[r][col]) }, TableOptions{}).
				OnChange(func() {
					changed++
					order.Set(sort)
				})
		})
	}, 500, 300)
	before := baseline()
	click(t, tt, "Name")
	if sort != (ui.SortOrder{Column: "Name"}) || changed != 1 {
		t.Fatalf("first click: %+v, changed %d", sort, changed)
	}
	click(t, tt, "Name")
	// The arrow's turn is the table's own; a host that rebuilds the table on
	// a sort shows the new order rather than a turning arrow.
	if !sort.Descending {
		t.Fatalf("second click: %+v", sort)
	}
	settles(t, tt, "sorted")
	if a, l := find(t, tt, "Ada"), find(t, tt, "Linus"); a.Y < l.Y {
		t.Errorf("descending: Ada above Linus")
	}
	cues(t, before, sound.Tick, sound.Tick)
	empty := uitest.Open(t, func() {
		Table("People", cols, 0, nil, func(int, int) {}, TableOptions{})
	}, 400, 200)
	if !empty.HasText("No rows") {
		t.Errorf("empty %q", empty.Texts())
	}
	// 第二颗 tester 也要当场结线：报告存在全局切片里，不点名就没人核对它。
	quiet(t, empty)
	panics(t, "no columns", func() {
		render(func() { Table("x", nil, 0, nil, func(int, int) {}, TableOptions{}) })
	})
}

// TestTableHeaderFollowsHost 查表头的箭头：宿主从别处改排序时，旧列的箭头要暗
// 下去、新列的要亮起来。转向与淡入都住在绘制期的补间里，只认 host 镜像那一路：
// 镜像缺了宿主->信号那一头，宿主自己改的排序永远进不了画面。
func TestTableHeaderFollowsHost(t *testing.T) {
	cols := []Column{{Title: "Name"}, {Title: "Age", Width: 60, End: true}}
	sort := ui.SortOrder{Column: "Name"}
	tt := uitest.Open(t, func() {
		Table("People", cols, len(people), &sort, func(r, col int) { ui.Text(people[r][col]) }, TableOptions{})
	}, 500, 300)
	settles(t, tt, "header")
	a := hush(t, tt, "header")
	sort = ui.SortOrder{Column: "Age"}
	moved(t, tt, a, "header")
	settles(t, tt, "turned")
}

// TestDataTableSelection checks the choice the table lights and the row it
// reports: 1.0 keeps the choice in a signal the table writes, no list state.
func TestDataTableSelection(t *testing.T) {
	cols := []Column{{Title: "Name"}, {Title: "Age", Width: 60, End: true}}
	choice, picked := -1, 0
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Table("People", cols, len(people), nil, func(r, col int) { ui.Text(people[r][col]) },
				TableOptions{Fill: true, Chosen: &choice, Picked: func(int) { picked++ }}).Style(s.Grow(1), s.MinHeight(0))
		})
	}, 500, 300)
	settles(t, tt, "rows")
	before := baseline()
	click(t, tt, "Linus")
	if choice != 2 || picked != 1 {
		t.Fatalf("click: row %d, picked %d", choice, picked)
	}
	cues(t, before, sound.Select)
}

func compare(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func TestSelectTable(t *testing.T) {
	// Checks belong to a set in 1.0: the header and the rows add and delete
	// keys, and the count follows from that.
	chosen := ui.NewSet[int]()
	cols := []Column{{Title: "Name"}}
	tt := uitest.Open(t, func() {
		SelectTable("People", cols, 3, chosen, func(r, _ int) { ui.Text(people[r][0]) }, SelectTableOptions{})
	}, 500, 300)
	before := baseline()
	click(t, tt, "Select row 2")
	if !chosen.Has(1) || chosen.Len() != 1 {
		t.Fatalf("row 2: %d chosen", chosen.Len())
	}
	click(t, tt, "Select all")
	if chosen.Len() != 3 {
		t.Fatalf("all from mixed: %d chosen", chosen.Len())
	}
	click(t, tt, "Select all")
	if chosen.Len() != 0 {
		t.Errorf("none: %d chosen", chosen.Len())
	}
	cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle)
	quiet(t, tt)
}

func TestExpandTable(t *testing.T) {
	open := ui.NewSet[int]()
	tt := uitest.Open(t, func() {
		ExpandTable("People", []Column{{Title: "Name"}}, 3, open, func(r, _ int) { ui.Text(people[r][0]) },
			func(r int) { ui.Text("Age " + people[r][1]) }, ExpandTableOptions{})
	}, 500, 400)
	before := baseline()
	click(t, tt, "Details for row 2")
	if !open.Has(1) || !tt.HasText("Age 45") {
		t.Fatalf("open: %v, %q", open.Has(1), tt.Texts())
	}
	// Find reports the text's own box, which the fold does not shrink, so
	// what is checked is that opening asks for frames and the detail stays.
	if !tt.FrameRequested() {
		t.Error("opening springs nothing")
	}
	settles(t, tt, "opened")
	if !tt.HasText("Age 45") {
		t.Errorf("detail gone once settled: %q", tt.Texts())
	}
	click(t, tt, "Details for row 2")
	settles(t, tt, "closed")
	if open.Has(1) || tt.HasText("Age 45") {
		t.Errorf("still open: %q", tt.Texts())
	}
	cues(t, before, sound.Toggle, sound.Toggle)
}

func TestEditTable(t *testing.T) {
	rows := [][]string{{"Ada", "36"}}
	at := [2]int{-1, -1}
	cols := []Column{{Title: "Name"}, {Title: "Age"}}
	tt := uitest.Open(t, func() {
		EditTable("People", cols, rows, &at, EditTableOptions{})
	}, 500, 300)
	before := baseline()
	click(t, tt, "Edit Name, row 1")
	if at != [2]int{0, 0} {
		t.Fatalf("edit: at %v", at)
	}
	tt.Command("selectAll")
	tt.Type("Grace")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if rows[0][0] != "Grace" || at != [2]int{-1, -1} {
		t.Fatalf("save: %q, at %v", rows[0][0], at)
	}
	cues(t, before, sound.Open, sound.Success)
	before = baseline()
	click(t, tt, "Edit Age, row 1")
	tt.Type("9")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if rows[0][1] != "36" || at != [2]int{-1, -1} {
		t.Errorf("cancel: %q, at %v", rows[0][1], at)
	}
	// Discarding is heard as leaving, never as saving.
	cues(t, before, sound.Open, sound.Close)
	panics(t, "ragged", func() {
		render(func() {
			a := [2]int{-1, -1}
			EditTable("x", cols, [][]string{{"a"}}, &a, EditTableOptions{})
		})
	})
	panics(t, "bad cell", func() {
		render(func() { a := [2]int{0, -1}; EditTable("x", cols, rows, &a, EditTableOptions{}) })
	})
	quiet(t, tt)
}

func TestTreeTable(t *testing.T) {
	rows := []TreeRow{{Cells: []string{"src", "2"}, Children: []TreeRow{{Cells: []string{"main.go", "1"}}}}, {Cells: []string{"go.mod", "1"}}}
	open := ui.NewSet[string]()
	tt := uitest.Open(t, func() {
		TreeTable("Files", []Column{{Title: "Name"}, {Title: "Files", Width: 60}}, rows, open, TreeTableOptions{})
	}, 500, 300)
	if tt.HasText("main.go") {
		t.Fatal("child shown while closed")
	}
	before := baseline()
	click(t, tt, "Expand src")
	if !open.Has("src") || !tt.HasText("main.go") {
		t.Fatalf("open: %q", tt.Texts())
	}
	cues(t, before, sound.Toggle)
	panics(t, "twins", func() {
		render(func() {
			TreeTable("x", []Column{{Title: "Name"}}, []TreeRow{{Cells: []string{"a"}}, {Cells: []string{"a"}}}, ui.NewSet[string](), TreeTableOptions{})
		})
	})
	quiet(t, tt)
}

func TestPivot(t *testing.T) {
	records := []Record{{"North", "Q1", 1}, {"North", "Q1", 2}, {"North", "Q2", 3}, {"South", "Q1", 4}}
	tt := uitest.Open(t, func() { Pivot("Sales", records, PivotOptions{}) }, 600, 300)
	settles(t, tt, "pivot")
	for _, want := range []string{"6", "4", "7", "10"} {
		if !tt.HasText(want) {
			t.Errorf("no %s in %q", want, tt.Texts())
		}
	}
	panics(t, "NaN", func() {
		render(func() { Pivot("x", []Record{{"a", "b", math.NaN()}}, PivotOptions{}) })
	})
}

func TestCompareTable(t *testing.T) {
	th := ui.LightTheme()
	tt := uitest.Open(t, func() {
		CompareTable("Plans", []string{"Free", "Pro"}, []Feature{{"Sync", []bool{false, true}}}, CompareTableOptions{})
	}, 600, 300)
	green := func() int {
		n, img := 0, tt.Image()
		for y := 0; y < 300; y++ {
			for x := 0; x < 600; x++ {
				if p := img.RGBAAt(x, y); near(p.R, th.Success.R) && near(p.G, th.Success.G) && near(p.B, th.Success.B) {
					n++
				}
			}
		}
		return n
	}
	if g := green(); g != 0 {
		t.Errorf("check drawn before it draws in: %d px", g)
	}
	find(t, tt, "Included")
	find(t, tt, "Not included")
	settles(t, tt, "checks")
	if g := green(); g < 10 {
		t.Errorf("check not drawn: %d px", g)
	}
}

// near 容得下反锯齿带来的几档误差。走整数相减：uint8 加过 8 会回绕，
// 255 与 255 反倒不算近似，凡是比白像素的断言一律数出 0。
func near(a, b uint8) bool { d := int(a) - int(b); return d <= 8 && d >= -8 }

func TestDiffTable(t *testing.T) {
	cols := []Column{{Title: "Key"}, {Title: "Value"}}
	rows := []DiffRow{{Change: ChangeAdded, Cells: []string{"port", "80"}}, {Change: ChangeRemoved, Cells: []string{"debug", "on"}},
		{Change: ChangeEdited, Cells: []string{"host", "b.dev"}, Before: []string{"host", "a.dev"}}}
	tt := uitest.Open(t, func() { DiffTable("Config", cols, rows, DiffTableOptions{}) }, 600, 300)
	for _, want := range []string{"Added", "Removed", "Changed", "a.dev", "b.dev"} {
		if !tt.HasText(want) {
			t.Errorf("no %s in %q", want, tt.Texts())
		}
	}
	panics(t, "edited without before", func() {
		render(func() {
			DiffTable("x", cols, []DiffRow{{Change: ChangeEdited, Cells: []string{"a", "b"}}}, DiffTableOptions{})
		})
	})
	quiet(t, tt)
}

func TestSpreadsheet(t *testing.T) {
	cells := [][]string{{"1", "2"}, {"3", "4"}}
	at := [2]int{0, 0}
	tt := uitest.Open(t, func() {
		Spreadsheet("Sheet", cells, &at)
	}, 600, 300)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if at != [2]int{1, 1} {
		t.Fatalf("arrows: at %v", at)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Command("selectAll")
	tt.Type("9")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if cells[1][1] != "9" {
		t.Fatalf("edit: %q", cells[1][1])
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if at != [2]int{1, 0} {
		t.Errorf("focus did not return to the sheet: at %v", at)
	}
	cues(t, before, sound.Tick, sound.Tick, sound.Open, sound.Tick, sound.Tick)
	panics(t, "outside", func() { render(func() { a := [2]int{2, 0}; Spreadsheet("x", cells, &a) }) })
	quiet(t, tt)
}

package data

import (
	"encoding/json"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestEditTableStartsFromCell(t *testing.T) {
	rows := [][]string{{"Ada", "36"}}
	at := [2]int{0, 0}
	tt := ui.NewTester(func() {
		EditTable("People", []Column{{Title: "Name"}, {Title: "Age"}}, rows, &at, EditTableOptions{})
	}, 500, 300)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if rows[0][0] != "Ada" || at != [2]int{-1, -1} {
		t.Errorf("saved %q, at %v", rows[0][0], at)
	}
}

func TestEditTableSwitchKeepsFocus(t *testing.T) {
	rows := [][]string{{"Ada", "36"}}
	at := [2]int{-1, -1}
	tt := ui.NewTester(func() {
		EditTable("People", []Column{{Title: "Name"}, {Title: "Age"}}, rows, &at, EditTableOptions{})
	}, 500, 300)
	click(t, tt, "Edit Name, row 1")
	click(t, tt, "Edit Age, row 1")
	tt.Command("selectAll")
	tt.Type("40")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if rows[0][0] != "Ada" || rows[0][1] != "40" || at != [2]int{-1, -1} {
		t.Errorf("rows %q, at %v", rows[0], at)
	}
}

func TestJSONTreeSlashKeys(t *testing.T) {
	var v any
	if err := json.Unmarshal([]byte(`{"a":{"b":{"x":1}},"a/b":{"y":2}}`), &v); err != nil {
		t.Fatal(err)
	}
	open := ui.NewSet[string]()
	tt := ui.NewTester(func() { JSONTree("Payload", v, open, JSONTreeOptions{}) }, 400, 400)
	for _, k := range []string{"$", "a", "b"} {
		click(t, tt, "Expand "+k)
		settles(t, tt, k)
	}
	if !slices.Contains(tt.Texts(), "x") || slices.Contains(tt.Texts(), "y") {
		t.Errorf("shows %q", tt.Texts())
	}
}

func TestNumbersAndListsMustBeSound(t *testing.T) {
	n := 1.0
	for name, p := range map[string]Property{
		"NaN step": {Name: "n", Value: &n, Max: 2, Step: math.NaN()},
		"Inf step": {Name: "n", Value: &n, Max: 2, Step: math.Inf(1)},
	} {
		panics(t, name, func() { render(func() { PropertyGrid("Props", []Property{p}) }) })
	}
	nan := math.NaN()
	panics(t, "NaN value", func() {
		render(func() { PropertyGrid("Props", []Property{{Name: "n", Value: &nan, Max: 2}}) })
	})
	for _, sizes := range [][]int{{-1, 10}, {0, 10}} {
		page, size := 0, 10
		panics(t, "size", func() {
			render(func() { TableFooter(42, &page, &size, TableFooterOptions{Sizes: sizes}) })
		})
	}
	var rs []Rule
	var q Query
	panics(t, "no fields", func() {
		render(func() { FilterBuilder("Filters", nil, []string{"is"}, &rs, FilterBuilderOptions{}) })
	})
	panics(t, "no operators", func() {
		render(func() { QueryBuilder("Query", []string{"Name"}, nil, &q, QueryBuilderOptions{}) })
	})
}

func TestReorderListRowsSlide(t *testing.T) {
	items := []string{"a", "b", "c", "d"}
	tt := ui.NewTester(func() { ReorderList("Steps", &items, ReorderListOptions{}) }, 400, 400)
	settles(t, tt, "list")
	old, slot := find(t, tt, "d").Y, find(t, tt, "c").Y
	click(t, tt, "d")
	tt.Key(ui.Alt, ui.KeyUp)
	tt.Frame()
	if y := find(t, tt, "d").Y; y < old-1 {
		t.Fatalf("d jumped to %v on the first frame, was %v", y, old)
	}
	tt.Advance(60 * time.Millisecond)
	mid := find(t, tt, "d").Y
	if !tt.FrameRequested() || mid <= slot+1 || mid > old+1 {
		t.Errorf("mid-slide d at %v, want between %v and %v", mid, slot, old)
	}
	settles(t, tt, "slide")
	if y := find(t, tt, "d").Y; y != slot {
		t.Errorf("d rests at %v, want %v", y, slot)
	}
	tt.Key(ui.Alt, ui.KeyUp)
	tt.Advance(60 * time.Millisecond)
	before := find(t, tt, "d").Y
	tt.Key(ui.Alt, ui.KeyUp)
	tt.Frame()
	// The row goes on from where it showed rather than starting the new slide
	// over: it keeps moving up, and no further in one frame than a row's
	// height, which is what a jump back to either place would cost it.
	if y := find(t, tt, "d").Y; y > before-1 || y < before-(old-slot) {
		t.Errorf("interrupted slide jumped from %v to %v", before, y)
	}
	settles(t, tt, "second slide")
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Key(ui.Alt, ui.KeyDown)
	tt.Frame()
	if a := find(t, tt, "a"); tt.FrameRequested() || find(t, tt, "d").Y != a.Y+old-slot {
		t.Errorf("reduced motion: pending %v, a %v, d %v", tt.FrameRequested(), a, find(t, tt, "d"))
	}
}

func TestColumnPickerRowsSlide(t *testing.T) {
	order, hidden := []string{"Name", "Age", "Role"}, ui.NewSet[string]()
	tt := ui.NewTester(func() { ColumnPicker("Columns", &order, hidden) }, 400, 400)
	settles(t, tt, "list")
	r, slot := find(t, tt, "Role"), find(t, tt, "Age").Y
	tt.ClickAt(ui.Point{X: r.X + r.W + 40, Y: r.Y + r.H/2})
	tt.Key(ui.Alt, ui.KeyUp)
	tt.Advance(60 * time.Millisecond)
	mid := find(t, tt, "Role").Y
	if !slices.Equal(order, []string{"Name", "Role", "Age"}) || mid <= slot+1 || mid > r.Y+1 {
		t.Errorf("order %v, Role at %v, want between %v and %v", order, mid, slot, r.Y)
	}
	settles(t, tt, "slide")
}

func TestRowActionsOpenByCallerIsSilent(t *testing.T) {
	chosen, open := -1, true
	before := baseline()
	tt := ui.NewTester(func() {
		RowActions("More actions", []Action{{"Edit", "pencil"}}, &chosen, &open)
	}, 500, 400)
	tt.Frame()
	cues(t, before)
}

// 弹层开了，按钮得知道自己开着：*open 原先没镜像，Expanded 与底色读的是装配那一眼的
// false——菜单画出来了，无障碍树里的按钮仍是收起的，宿主在外面关它也不动。
func TestExportMenuExpandedFollowsOpen(t *testing.T) {
	chosen, open := -1, false
	tt := ui.NewTester(func() {
		ExportMenu("Export", []Export{{"CSV", "a,b"}, {"JSON", `["a","b"]`}}, &chosen, &open)
	}, 500, 400)
	settles(t, tt, "export")
	info, ok := tt.AccessByRole(ui.RoleButton, "Export")
	if !ok {
		t.Fatal("没有 Export 按钮")
	}
	if info.Expanded {
		t.Fatal("没点开就报了展开")
	}
	click(t, tt, "Export")
	settles(t, tt, "open")
	if info, _ := tt.AccessByRole(ui.RoleButton, "Export"); !info.Expanded {
		t.Error("弹层开了，按钮仍报收起")
	}
	// 宿主自己在外面收起（快捷键、别处点了一下），镜像是双向的， Expanded 要跟着灭。
	open = false
	tt.Advance(2 * time.Second)
	if info, _ := tt.AccessByRole(ui.RoleButton, "Export"); info.Expanded {
		t.Error("宿主已收起，按钮仍报展开")
	}
	quietIn(t, tt, "export_menu.go")
	quietIn(t, tt, "helpers_rules.go")
}

// 同一处坑在「…」按钮上：密集表格的行菜单靠展开态告诉读屏软件菜单在不在，
// 开合不进信号就永远停在装配那一眼。
func TestRowActionsExpandedFollowsOpen(t *testing.T) {
	chosen, open := -1, false
	tt := ui.NewTester(func() {
		RowActions("More actions", []Action{{"Edit", "pencil"}, {"Delete", "trash-2"}}, &chosen, &open)
	}, 500, 400)
	settles(t, tt, "row actions")
	if info, _ := tt.AccessByRole(ui.RoleButton, "More actions"); info.Expanded {
		t.Fatal("没点开就报了展开")
	}
	click(t, tt, "More actions")
	settles(t, tt, "open")
	if info, _ := tt.AccessByRole(ui.RoleButton, "More actions"); !info.Expanded {
		t.Error("弹层开了，按钮仍报收起")
	}
	click(t, tt, "Delete")
	settles(t, tt, "closed")
	if chosen != 1 {
		t.Errorf("chosen %d", chosen)
	}
	if info, _ := tt.AccessByRole(ui.RoleButton, "More actions"); info.Expanded {
		t.Error("选定之后菜单关了，按钮仍报展开")
	}
	quietIn(t, tt, "row_actions.go")
	quietIn(t, tt, "helpers_rules.go")
}

package data

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// swipe drags by dx in frame steps, then releases.
func swipe(tt *ui.Tester, x, y, dx float32) {
	tt.PressButton(ui.Point{X: x, Y: y}, 0, 1)
	for i := 1; i <= 8; i++ {
		tt.MoveTo(ui.Point{X: x + dx*float32(i)/8, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	tt.ReleaseButton(ui.Point{X: x + dx, Y: y}, 0)
	tt.Frame()
}

func TestVirtualList(t *testing.T) {
	chosen, changed := ui.NewSignal(-1), 0
	tt := uitest.Open(t, func() {
		VirtualList("Rows", 10000, chosen, func(i int, _ ui.ListRow) { ui.Text(fmt.Sprint("Row ", i)) }, VirtualListOptions{}).OnChange(func() { changed++ })
	}, 400, 400)
	if !tt.HasText("Row 0") || tt.HasText("Row 9999") {
		t.Fatalf("not a virtual list: %d texts", len(tt.Texts()))
	}
	settles(t, tt, "list")
	before := baseline()
	click(t, tt, "Row 2")
	if chosen.Peek() != 2 || changed != 1 {
		t.Errorf("click: chosen %d, changed %d", chosen.Peek(), changed)
	}
	cues(t, before, sound.Select)
	panics(t, "height", func() {
		render(func() { VirtualList("x", 1, nil, func(int, ui.ListRow) {}, VirtualListOptions{Height: -1}) })
	})
}

// KeepAccent is the list's promise, not the host's: with the option the
// chosen row keeps the accent while the keyboard focus sits elsewhere, and
// without it the list keeps the quiet gray the platform gives an unfocused
// choice. A host painting a chosen row over this cannot tell which look won,
// so the knob has to come from here.
func TestVirtualListKeepAccent(t *testing.T) {
	// accent counts the accent-colored pixels across the chosen row.
	accent := func(o VirtualListOptions) int {
		chosen := ui.NewSignal(1)
		tt := uitest.Open(t, func() {
			VirtualList("Rows", 4, chosen, func(i int, _ ui.ListRow) { ui.Text(fmt.Sprint("Row ", i)) }, o)
		}, 300, 200)
		settles(t, tt, "list")
		r := find(t, tt, "Row 1")
		return band(tt, r.Y, r.Y+r.H, ui.LightTheme().Accent)
	}
	plain, kept := accent(VirtualListOptions{}), accent(VirtualListOptions{KeepAccent: true})
	if kept == 0 || plain*2 >= kept {
		t.Errorf("accent pixels: %d without KeepAccent, %d with it", plain, kept)
	}
}

func TestGroupedList(t *testing.T) {
	groups := []Group{{"Fruit", []string{"Apple", "Pear"}}, {"Greens", []string{"Kale"}}}
	chosen := [2]int{-1, -1}
	tt := uitest.Open(t, func() { GroupedList("Food", groups, &chosen, GroupedListOptions{}) }, 400, 400)
	before := baseline()
	click(t, tt, "Kale")
	if chosen != [2]int{1, 0} {
		t.Errorf("chose %v", chosen)
	}
	cues(t, before, sound.Select)
	panics(t, "not an item", func() {
		render(func() { ch := [2]int{0, 5}; GroupedList("x", groups, &ch, GroupedListOptions{}) })
	})
	quiet(t, tt)
}

func TestReorderList(t *testing.T) {
	items := []string{"a", "b", "c"}
	tt := uitest.Open(t, func() { ReorderList("Steps", &items, ReorderListOptions{}) }, 400, 400)
	before := baseline()
	click(t, tt, "b")
	tt.Key(ui.Alt, ui.KeyUp)
	tt.Frame()
	if !slices.Equal(items, []string{"b", "a", "c"}) {
		t.Fatalf("Alt+Up: %v", items)
	}
	tt.Key(ui.Alt, ui.KeyDown)
	tt.Key(ui.Alt, ui.KeyDown)
	tt.Frame()
	if !slices.Equal(items, []string{"a", "c", "b"}) {
		t.Errorf("Alt+Down twice: %v", items)
	}
	cues(t, before, sound.Drop, sound.Drop, sound.Drop)
	quiet(t, tt)
}

func TestSwipeList(t *testing.T) {
	items, archived := []string{"Mail", "News", "Bills"}, []string(nil)
	tt := uitest.Open(t, func() { SwipeList("Inbox", &items, &archived) }, 400, 400)
	settles(t, tt, "list")
	before := baseline()
	r := find(t, tt, "News")
	swipe(tt, r.X+r.W/2, r.Y+r.H/2, -300)
	// The row slides off first, then the list closes up.
	tt.Advance(time.Second)
	settles(t, tt, "deleted")
	if !slices.Equal(items, []string{"Mail", "Bills"}) || archived != nil {
		t.Fatalf("swipe left: items %v, archived %v", items, archived)
	}
	r = find(t, tt, "Bills")
	swipe(tt, r.X+r.W/2, r.Y+r.H/2, 300)
	tt.Advance(time.Second)
	settles(t, tt, "archived")
	if !slices.Equal(items, []string{"Mail"}) || !slices.Equal(archived, []string{"Bills"}) {
		t.Fatalf("swipe right: items %v, archived %v", items, archived)
	}
	r = find(t, tt, "Mail")
	// Held still before release: no throw.
	tt.PressButton(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0, 1)
	tt.MoveTo(ui.Point{X: r.X + r.W/2 + 60, Y: r.Y + r.H/2})
	tt.Advance(300 * time.Millisecond)
	tt.ReleaseButton(ui.Point{X: r.X + r.W/2 + 60, Y: r.Y + r.H/2}, 0)
	tt.Frame()
	settles(t, tt, "short swipe")
	if len(items) != 1 {
		t.Fatalf("a short swipe removed the row")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDelete)
	tt.Frame()
	if len(items) != 0 {
		t.Errorf("Delete key: %v", items)
	}
	cues(t, before, sound.Delete, sound.Swipe, sound.Delete)
}

func TestCardList(t *testing.T) {
	cards := []Card{{"Free", "For one", "user"}, {"Team", "For five", "users"}}
	chosen := -1
	tt := uitest.Open(t, func() { CardList("Plans", cards, &chosen) }, 400, 400)
	settles(t, tt, "cards")
	r := find(t, tt, "Team")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Error("no lift on hover")
	}
	before := baseline()
	click(t, tt, "Team")
	if chosen != 1 {
		t.Errorf("chose %d", chosen)
	}
	cues(t, before, sound.Tap)
}

// 选中那一张要真的亮起来。件原先把 *chosen 抄成 shown：Checked 是个定死的 bool，
// 边框补间的目标里一个信号也没读到，于是点了不亮、宿主从外面换选（回填草稿）
// 也不灭，两张卡全冻在装配那一眼。
func TestCardListSelectionFollows(t *testing.T) {
	cards := []Card{{"Free", "For one", "user"}, {"Team", "For five", "users"}}
	chosen := -1
	tt := uitest.Open(t, func() { CardList("Plans", cards, &chosen) }, 400, 400)
	settles(t, tt, "cards")
	if tt.Checked("Free") || tt.Checked("Team") {
		t.Fatal("没选就报了选中")
	}
	th := ui.LightTheme()
	// 数卡片顶边那几行里的 Accent：边框补间跟涨到 1 才涂得上，没跟住就一直是 0。
	rim := func(name string) int {
		r := find(t, tt, name)
		return band(tt, r.Y, r.Y+3, th.Accent)
	}
	if rim("Free")+rim("Team") != 0 {
		t.Fatalf("未选中就有了选中色的边框: Free %d, Team %d", rim("Free"), rim("Team"))
	}
	click(t, tt, "Team")
	settles(t, tt, "chose")
	if !tt.Checked("Team") || tt.Checked("Free") {
		t.Errorf("点了 Team 之后: team=%v free=%v", tt.Checked("Team"), tt.Checked("Free"))
	}
	if rim("Team") == 0 {
		t.Error("点了 Team，边框补间仍停在 Border")
	}
	// 宿主绕过点击换选，选中要跟着挪回去，不然这一张永远亮着。
	chosen = 0
	tt.Advance(time.Second)
	if !tt.Checked("Free") || tt.Checked("Team") {
		t.Errorf("宿主换选之后: free=%v team=%v", tt.Checked("Free"), tt.Checked("Team"))
	}
	if rim("Free") == 0 || rim("Team") != 0 {
		t.Errorf("宿主换选之后边框没挪: Free %d, Team %d", rim("Free"), rim("Team"))
	}
	quiet(t, tt)
}

func TestGridView(t *testing.T) {
	tiles := []Tile{{"Photos", "image"}, {"Music", "music"}, {"Docs", "file-text"}}
	chosen := -1
	tt := uitest.Open(t, func() { GridView("Apps", tiles, &chosen, GridViewOptions{}) }, 500, 400)
	before := baseline()
	click(t, tt, "Music")
	if chosen != 1 {
		t.Errorf("chose %d", chosen)
	}
	cues(t, before, sound.Select)
	quiet(t, tt)
}

func TestColumnPicker(t *testing.T) {
	order := []string{"Name", "Size", "Date"}
	hidden := ui.NewSet[string]()
	tt := uitest.Open(t, func() { ColumnPicker("Columns", &order, hidden) }, 400, 400)
	before := baseline()
	r := find(t, tt, "Size")
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	if !hidden.Has("Size") {
		t.Fatalf("Size not hidden")
	}
	rows, _ := tt.Find("Date")
	tt.ClickAt(ui.Point{X: rows.X + rows.W + 40, Y: rows.Y + rows.H/2})
	tt.Key(ui.Alt, ui.KeyUp)
	tt.Frame()
	if !slices.Equal(order, []string{"Name", "Date", "Size"}) {
		t.Errorf("Alt+Up: %v", order)
	}
	cues(t, before, sound.Toggle, sound.Drop)
	quiet(t, tt)
}

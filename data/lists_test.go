package data

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// swipe drags by dx in frame steps, then releases.
func swipe(tt *ui.Tester, x, y, dx float32) {
	tt.Press(x, y)
	for i := 1; i <= 8; i++ {
		tt.Move(x+dx*float32(i)/8, y)
		tt.Advance(16 * time.Millisecond)
	}
	tt.Release(x+dx, y)
	tt.Frame()
}

func TestVirtualList(t *testing.T) {
	chosen, changed := -1, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if VirtualList("Rows", 10000, &chosen, func(i int) { ui.Text(fmt.Sprint("Row ", i)) }, VirtualListOptions{}).Changed() {
			changed++
		}
	}, 400, 400)
	if !tt.HasText("Row 0") || tt.HasText("Row 9999") || !tt.FramePending() {
		t.Fatalf("not a virtual list fading in: %d texts", len(tt.Texts()))
	}
	settles(t, tt, "list")
	before := baseline()
	click(t, tt, "Row 2")
	if chosen != 2 || changed != 1 {
		t.Errorf("click: chosen %d, changed %d", chosen, changed)
	}
	cues(t, before, sound.Select)
	panics(t, "height", func() {
		render(func() { VirtualList("x", 1, nil, func(int) {}, VirtualListOptions{Height: -1}) })
	})
}

// KeepAccent is the list's promise, not the host's: with the
// option the chosen row stays in the accent while the keyboard
// focus sits elsewhere, and without it the list keeps AppKit's
// quiet gray. A host painting a chosen row over this cannot tell
// which look won, so the knob has to come from here.
func TestVirtualListKeepAccent(t *testing.T) {
	chosen := 1
	look := func(o VirtualListOptions) (emphasized, focused bool) {
		// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
		var st ui.ListState
		o.State = &st
		tt := ui.NewTester(func() {
			VirtualList("Rows", 4, &chosen, func(i int) { ui.Text(fmt.Sprint("Row ", i)) }, o)
			// Read in the same pass: a ListState only knows the list it built this frame.
			emphasized, focused = st.Emphasized(), st.Focused()
		}, 300, 200)
		tt.Frame()
		return emphasized, focused
	}
	if e, f := look(VirtualListOptions{}); e || f {
		t.Fatalf("a plain list with the keys elsewhere: emphasized %v, focused %v", e, f)
	}
	if e, _ := look(VirtualListOptions{KeepAccent: true}); !e {
		t.Error("KeepAccent did not reach the list: the chosen row still goes gray without the focus")
	}
}

func TestGroupedList(t *testing.T) {
	groups := []Group{{"Fruit", []string{"Apple", "Pear"}}, {"Greens", []string{"Kale"}}}
	chosen := [2]int{-1, -1}
	tt := ui.NewTester(func() { GroupedList("Food", groups, &chosen, GroupedListOptions{}) }, 400, 400)
	before := baseline()
	click(t, tt, "Kale")
	if chosen != [2]int{1, 0} {
		t.Errorf("chose %v", chosen)
	}
	cues(t, before, sound.Select)
	panics(t, "not an item", func() {
		render(func() { ch := [2]int{0, 5}; GroupedList("x", groups, &ch, GroupedListOptions{}) })
	})
}

func TestReorderList(t *testing.T) {
	items := []string{"a", "b", "c"}
	tt := ui.NewTester(func() { ReorderList("Steps", &items, ReorderListOptions{}) }, 400, 400)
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
}

func TestSwipeList(t *testing.T) {
	items, archived := []string{"Mail", "News", "Bills"}, []string(nil)
	tt := ui.NewTester(func() { SwipeList("Inbox", &items, &archived) }, 400, 400)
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
	tt.Press(r.X+r.W/2, r.Y+r.H/2)
	tt.Move(r.X+r.W/2+60, r.Y+r.H/2)
	tt.Advance(300 * time.Millisecond)
	tt.Release(r.X+r.W/2+60, r.Y+r.H/2)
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
	tt := ui.NewTester(func() { CardList("Plans", cards, &chosen) }, 400, 400)
	settles(t, tt, "cards")
	r := find(t, tt, "Team")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if !tt.FramePending() {
		t.Error("no lift on hover")
	}
	before := baseline()
	click(t, tt, "Team")
	if chosen != 1 {
		t.Errorf("chose %d", chosen)
	}
	cues(t, before, sound.Tap)
}

func TestGridView(t *testing.T) {
	tiles := []Tile{{"Photos", "image"}, {"Music", "music"}, {"Docs", "file-text"}}
	chosen := -1
	tt := ui.NewTester(func() { GridView("Apps", tiles, &chosen, GridViewOptions{}) }, 500, 400)
	before := baseline()
	click(t, tt, "Music")
	if chosen != 1 {
		t.Errorf("chose %d", chosen)
	}
	cues(t, before, sound.Select)
}

func TestColumnPicker(t *testing.T) {
	order := []string{"Name", "Size", "Date"}
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	var hidden ui.Selection[string]
	tt := ui.NewTester(func() { ColumnPicker("Columns", &order, &hidden) }, 400, 400)
	before := baseline()
	r := find(t, tt, "Size")
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if !hidden.Has("Size") {
		t.Fatalf("Size not hidden")
	}
	rows, _ := tt.Find("Date")
	tt.ClickAt(rows.X+rows.W+40, rows.Y+rows.H/2)
	tt.Key(ui.Alt, ui.KeyUp)
	tt.Frame()
	if !slices.Equal(order, []string{"Name", "Date", "Size"}) {
		t.Errorf("Alt+Up: %v", order)
	}
	cues(t, before, sound.Toggle, sound.Drop)
}

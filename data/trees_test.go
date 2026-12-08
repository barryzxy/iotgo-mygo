package data

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCheckTree(t *testing.T) {
	nodes := []Node{{"Fruit", []Node{{"Apple", nil}, {"Pear", nil}}}, {"Kale", nil}}
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	var checked ui.Selection[string]
	changed := 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if CheckTree("Food", nodes, &checked).Changed() {
			changed++
		}
	}, 400, 400)
	before := baseline()
	click(t, tt, "Fruit")
	if !checked.Has("Fruit/Apple") || !checked.Has("Fruit/Pear") || checked.Len() != 2 {
		t.Fatalf("parent check: %d checked", checked.Len())
	}
	click(t, tt, "Apple")
	if checked.Has("Fruit/Apple") || !checked.Has("Fruit/Pear") {
		t.Fatalf("leaf uncheck failed")
	}
	click(t, tt, "Fruit")
	if checked.Len() != 2 || changed != 3 {
		t.Errorf("mixed parent click: %d checked, changed %d", checked.Len(), changed)
	}
	cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle)
	panics(t, "slash", func() {
		render(func() { var s ui.Selection[string]; CheckTree("x", []Node{{"a/b", nil}}, &s) })
	})
}

func TestDirTree(t *testing.T) {
	dirs := []Dir{{"src", 12, []Dir{{"lib", 4, nil}}}, {"docs", 3, nil}}
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	var open ui.Selection[string]
	chosen := ""
	tt := ui.NewTester(func() { DirTree("Files", dirs, &open, &chosen, DirTreeOptions{}) }, 400, 400)
	if tt.HasText("lib") || !tt.HasText("12") {
		t.Fatalf("start %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Expand src")
	if !open.Has("src") || !tt.HasText("lib") || !tt.FramePending() {
		t.Fatalf("open: %q", tt.Texts())
	}
	settles(t, tt, "opened")
	click(t, tt, "lib")
	if chosen != "src/lib" {
		t.Errorf("chose %q", chosen)
	}
	cues(t, before, sound.Toggle, sound.Select)
	panics(t, "negative count", func() {
		render(func() {
			var o ui.Selection[string]
			s := ""
			DirTree("x", []Dir{{"a", -1, nil}}, &o, &s, DirTreeOptions{})
		})
	})
}

// TestTree checks the column a note browser draws: folders and their notes in
// one list, a shut folder hiding its rows.
func TestTree(t *testing.T) {
	hits := 0
	items := []Item{
		{Key: "f1", Name: "Ports", Folder: true, Count: 2, ShowCount: true, Children: []Item{
			{Key: "n1", Name: "502"},
			{Key: "n2", Name: "5060", Trailing: func() {
				cell := ui.Row().Label("Jump to line 3").Style(style.Gap(3), style.Padding(1, 5), style.Radius(7), style.Cursor(style.CursorPointer))
				cell.Children(func() { ui.Text("Line 3").Style(style.FontSize(10)) })
				// TODO(mygo 1.0): this handler changes hits, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				cell.OnClick(func() {
					hits++
				})
			}},
		}},
		{Key: "f2", Name: "Sites", Folder: true, Count: 0, ShowCount: true},
	}
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	var open ui.Selection[string]
	chosen := ""
	tt := ui.NewTester(func() { Tree("Notes", items, &open, &chosen, TreeOptions{}) }, 400, 400)
	if tt.HasText("502") || !tt.HasText("Sites") {
		t.Fatalf("shut folder %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Expand Ports")
	if !open.Has("f1") || !tt.HasText("502") {
		t.Fatalf("open: %q", tt.Texts())
	}
	// The arrow opens a folder and nothing else: a click that meant to look
	// inside must not also answer "which one did you pick".
	if chosen != "" {
		t.Errorf("the arrow chose %q", chosen)
	}
	settles(t, tt, "opened")
	click(t, tt, "5060")
	if chosen != "n2" {
		t.Fatalf("chose %q", chosen)
	}
	// A row's own button is the row's business: the hit badge jumps the editor
	// and leaves the choice where it was.
	click(t, tt, "Jump to line 3")
	if hits != 1 || chosen != "n2" {
		t.Errorf("trailing tap: hits %d, chose %q", hits, chosen)
	}
	// A folder row opens what it holds, so the click that lands on a directory
	// shows it instead of only naming it.
	click(t, tt, "Sites")
	if chosen != "f2" || open.Has("f2") {
		t.Errorf("leaf folder: chose %q, open %v", chosen, open.Has("f2"))
	}
	cues(t, before, sound.Toggle, sound.Select, sound.Select)
	panics(t, "twin keys", func() {
		render(func() {
			var o ui.Selection[string]
			s := ""
			Tree("x", []Item{{Key: "a", Name: "1"}, {Key: "a", Name: "2"}}, &o, &s, TreeOptions{})
		})
	})
	panics(t, "no rows", func() {
		render(func() {
			var o ui.Selection[string]
			s := ""
			Tree("x", nil, &o, &s, TreeOptions{})
		})
	})
}

// TestTreeStale checks the cursor when the chosen row is not on screen: the
// note was deleted, the folder shut, the filter moved on.
func TestTreeStale(t *testing.T) {
	items := []Item{{Key: "f1", Name: "Ports", Folder: true, Children: []Item{{Key: "n1", Name: "502"}}}}
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	var open ui.Selection[string]
	// A choice that no longer has a row must sit the cursor on none. Leaving
	// it at zero makes the first row already selected, so the first click on
	// it changes nothing and answers nobody.
	chosen := "gone"
	tapped := ""
	tt := ui.NewTester(func() {
		Tree("Notes", items, &open, &chosen, TreeOptions{Tap: func(key string) { tapped = key }})
	}, 400, 400)
	click(t, tt, "Ports")
	if tapped != "f1" || chosen != "f1" {
		t.Fatalf("stale choice: tapped %q, chose %q", tapped, chosen)
	}
	// Tap takes the fold over: the tree leaves it alone so the host can open
	// the folder and note where the next note lands, in one gesture or neither.
	if open.Has("f1") {
		t.Error("Tap was given but the tree folded the folder too")
	}
}

// TestTreeEmpty checks a column with nothing in it still says something.
func TestTreeEmpty(t *testing.T) {
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	var open ui.Selection[string]
	chosen := ""
	tt := ui.NewTester(func() {
		Tree("Notes", nil, &open, &chosen, TreeOptions{Empty: func() {
			ui.Text("Nothing Found")
		}})
	}, 400, 400)
	if !tt.HasText("Nothing Found") {
		t.Fatalf("empty %q", tt.Texts())
	}
}

// TestTreeKids checks a host that lists a shut folder without what is
// inside it. The arrow is where that fold gets opened, so it has to stand
// there even when this frame carries no children at all.
func TestTreeKids(t *testing.T) {
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	var st ui.ListState
	items := []Item{{Key: "f1", Name: "Ports", Folder: true, Kids: true}, {Key: "n9", Name: "502"}}
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	var open ui.Selection[string]
	chosen := ""
	tt := ui.NewTester(func() {
		Tree("Notes", items, &open, &chosen, TreeOptions{State: &st})
	}, 400, 400)
	if _, ok := tt.Access("Expand 502"); ok {
		t.Fatal("a note row was given an arrow to open")
	}
	click(t, tt, "Expand Ports")
	if !open.Has("f1") || chosen != "" {
		t.Fatalf("kids fold: open %v, chose %q", open.Has("f1"), chosen)
	}
	// The list counts rows while the host names them, so the identity the
	// host gave has to come back out of the state it lent.
	if key, ok := st.Key(0).(string); !ok || key != "f1" {
		t.Errorf("row identity is %v, want the item key", st.Key(0))
	}
	if st.Label(0) != "Ports" {
		t.Errorf("row label = %q, want the row's name", st.Label(0))
	}
}

func TestJSONTree(t *testing.T) {
	var v any
	if err := json.Unmarshal([]byte(`{"name":"Ada","age":36,"tags":["x"],"ok":true,"none":null}`), &v); err != nil {
		t.Fatal(err)
	}
	th := ui.LightTheme()
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	var open ui.Selection[string]
	tt := ui.NewTester(func() { JSONTree("Payload", v, &open, JSONTreeOptions{}) }, 400, 400)
	if !tt.HasText("{5}") || tt.HasText(`"Ada"`) {
		t.Fatalf("closed %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Expand $")
	settles(t, tt, "opened")
	for _, want := range []string{`"Ada"`, "36", "true", "null", "[1]"} {
		if !tt.HasText(want) {
			t.Errorf("no %s in %q", want, tt.Texts())
		}
	}
	r := find(t, tt, `"Ada"`)
	if !tinted(tt, r, th.Success) {
		t.Error("strings are not in the success color")
	}
	cues(t, before, sound.Toggle)
	panics(t, "int", func() {
		render(func() { var o ui.Selection[string]; JSONTree("x", 3, &o, JSONTreeOptions{}) })
	})
}

// tinted reports whether r holds ink near color k.
func tinted(tt *ui.Tester, r ui.Rect, k style.Color) bool {
	img := tt.Image()
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); near(p.R, k.R) && near(p.G, k.G) && near(p.B, k.B) {
				return true
			}
		}
	}
	return false
}

func TestKVTable(t *testing.T) {
	pairs := []Pair{{"Host", "a.dev"}, {"Port", "443"}}
	changed := 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if KVTable("Server", pairs, KVTableOptions{}).Changed() {
			changed++
		}
	}, 500, 300)
	before := baseline()
	click(t, tt, "Copy Port")
	if tt.Clipboard() != "443" || changed != 1 || !tt.FramePending() {
		t.Fatalf("copy: %q, changed %d", tt.Clipboard(), changed)
	}
	th := ui.LightTheme()
	tt.Advance(500 * time.Millisecond)
	if !tinted(tt, find(t, tt, "Copy Port"), th.Success) {
		t.Error("no check after copying")
	}
	// The check holds 1.5 s, then crossfades back.
	tt.Advance(2 * time.Second)
	if tt.FramePending() || tinted(tt, find(t, tt, "Copy Port"), th.Success) {
		t.Error("check did not turn back")
	}
	cues(t, before, sound.Pop)
	panics(t, "twin keys", func() {
		render(func() { KVTable("x", []Pair{{"a", "1"}, {"a", "2"}}, KVTableOptions{}) })
	})
}

func TestPropertyGrid(t *testing.T) {
	name, visible, size := "Box", false, 10.0
	changed := 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if PropertyGrid("Layer", []Property{{Name: "Name", Value: &name}, {Name: "Visible", Value: &visible},
			{Name: "Size", Value: &size, Min: 0, Max: 100}}).Changed() {
			changed++
		}
	}, 500, 300)
	settles(t, tt, "grid")
	before := baseline()
	// Name texts match the editors' labels: go by Tab.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !visible {
		t.Fatal("switch did not flip")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Type("2")
	tt.Frame()
	if name != "Box2" {
		t.Fatalf("name %q", name)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if size != 11 || changed != 3 {
		t.Errorf("size %v, changed %d", size, changed)
	}
	cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	panics(t, "bad bounds", func() {
		render(func() {
			v := 5.0
			PropertyGrid("x", []Property{{Name: "n", Value: &v, Min: 10, Max: 1}})
		})
	})
	panics(t, "int", func() {
		render(func() { v := 5; PropertyGrid("x", []Property{{Name: "n", Value: &v}}) })
	})
}

// TestTreeDragRows checks a row dragged onto another: the value that lands is
// the one the host handed Drag, only the rows that said they take it answer,
// and the press that dragged a row is not also a click on it.
func TestTreeDragRows(t *testing.T) {
	items := []Item{
		{Key: "p1", Name: "Alpha"},
		{Key: "p2", Name: "Beta"},
		{Key: "n1", Name: "Note"},
	}
	var dropped []string
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	var open ui.Selection[string]
	chosen := ""
	tt := ui.NewTester(func() {
		Tree("Notes", items, &open, &chosen, TreeOptions{
			Drag: func(key string) any {
				if key == "n1" {
					return "carry"
				}
				return nil
			},
			Takes: func(key string, v any) bool { return key == "p1" },
			Drop:  func(key string, v any) { dropped = append(dropped, key+":"+v.(string)) },
		})
	}, 400, 400)
	// Beta takes nothing, so the row must stay silent rather than guess.
	drag(tt, find(t, tt, "Note"), find(t, tt, "Beta"), 0)
	if len(dropped) != 0 {
		t.Fatalf("dropped on a row that takes nothing: %v", dropped)
	}
	drag(tt, find(t, tt, "Note"), find(t, tt, "Alpha"), 0)
	if len(dropped) != 1 || dropped[0] != "p1:carry" {
		t.Fatalf("dropped %v, want the value on the row that took it", dropped)
	}
	if chosen != "" {
		t.Errorf("the drag also chose %q", chosen)
	}
	// A row with nothing to drag still answers the click it always did.
	click(t, tt, "Beta")
	if chosen != "p2" {
		t.Errorf("click after the drags: chose %q", chosen)
	}
	// And so does a row that has something to drag: the source is the list's
	// own row, so a press that never moved is a click, not a short drag.
	// A draggable tree that stopped answering clicks would be a dead
	// sidebar.
	click(t, tt, "Note")
	if chosen != "n1" {
		t.Errorf("clicking a draggable row: chose %q, want %q", chosen, "n1")
	}
}

// TestTreeRowMenu checks a row's context menu: the secondary click opens
// what the host filled for that row, and a row the host declined pops
// nothing at all. A left click still chooses: the flag a menu sets sits
// outside the one a press looks for, and a tree that stopped answering
// clicks would be a dead sidebar.
func TestTreeRowMenu(t *testing.T) {
	renamed, removed := "", ""
	items := []Item{
		{Key: "f1", Name: "Ports", Folder: true},
		{Key: "n1", Name: "Note"},
	}
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	var open ui.Selection[string]
	chosen := ""
	tt := ui.NewTester(func() {
		Tree("Notes", items, &open, &chosen, TreeOptions{
			Menu: func(key string) func(m *ui.Menu) {
				if key != "f1" {
					return nil
				}
				return func(m *ui.Menu) {
					if m.Item("Rename").Chosen() {
						renamed = key
					}
					m.Separator()
					// A refused action is still named, only unpressable: saying
					// "no" by hiding the line leaves people hunting for it.
					if m.Item("Delete").Disabled(true).Chosen() {
						removed = key
					}
				}
			},
		})
	}, 400, 400)
	tt.RightClick("Ports")
	settles(t, tt, "row menu")
	if menu := tt.Menu(); len(menu) != 3 || menu[0] != "Rename" || menu[1] != "-" || menu[2] != "Delete" {
		t.Fatalf("menu %q, want the rename, a line and a disabled delete", menu)
	}
	// A row the host left nil has no menu: an empty pop reads as broken.
	tt.CloseMenu()
	tt.RightClick("Note")
	settles(t, tt, "row without a menu")
	if menu := tt.Menu(); menu != nil {
		t.Fatalf("a row with nothing to offer popped %q", menu)
	}
	tt.CloseMenu()
	tt.RightClick("Ports")
	settles(t, tt, "menu again")
	if err := tt.ChooseMenuItem("Rename"); err != nil {
		t.Fatalf("choose the item: %v", err)
	}
	if renamed != "f1" {
		t.Errorf("choosing the item left renamed %q, want the row's key", renamed)
	}
	if removed != "" {
		t.Errorf("a disabled item was chosen: %q", removed)
	}
	// The list's own press is untouched: this is the one thing a menu could
	// have broken, and it breaks quietly (a row that only answers the right
	// button looks like a tree that ignores people).
	click(t, tt, "Note")
	if chosen != "n1" {
		t.Errorf("click after a menu: chose %q, want %q", chosen, "n1")
	}
}

// TestTreeRowMenuKey checks the keyboard half of the hook: the menu key
// opens the menu of the row under the cursor, so a row's rename and
// delete need no pointer. The kernel does this for any list row that
// carries a menu, which is what TreeOptions.Menu has to hand over — a
// tree giving the arrow the menu instead would leave the key mute.
func TestTreeRowMenuKey(t *testing.T) {
	items := []Item{
		{Key: "f1", Name: "Ports", Folder: true},
		{Key: "n1", Name: "Note"},
	}
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	var open ui.Selection[string]
	chosen := ""
	tt := ui.NewTester(func() {
		Tree("Notes", items, &open, &chosen, TreeOptions{
			Menu: func(key string) func(m *ui.Menu) {
				if key != "f1" {
					return nil
				}
				return func(m *ui.Menu) {
					m.Item("Rename")
				}
			},
		})
	}, 400, 400)
	tt.Frame()
	tt.Click("Ports")
	tt.Key(0, ui.KeyContextMenu)
	settles(t, tt, "the menu key")
	if menu := tt.Menu(); len(menu) != 1 || menu[0] != "Rename" {
		t.Fatalf("the menu key opened %q over the chosen folder row, want its rename", menu)
	}
	// The key follows the cursor, not the last click: move it to a leaf
	// and the row the host declined must pop nothing, not the folder's.
	tt.CloseMenu()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyContextMenu)
	settles(t, tt, "the menu key on a leaf")
	if menu := tt.Menu(); menu != nil {
		t.Fatalf("the menu key popped %q for a row with nothing to offer", menu)
	}
}

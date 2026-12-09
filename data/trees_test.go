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
	checked := ui.NewSet[string]()
	tt := ui.NewTester(func() {
		CheckTree("Food", nodes, checked)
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
	if checked.Len() != 2 {
		t.Errorf("mixed parent click: %d checked", checked.Len())
	}
	cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle)
	panics(t, "slash", func() {
		render(func() { CheckTree("x", []Node{{"a/b", nil}}, ui.NewSet[string]()) })
	})
}

func TestDirTree(t *testing.T) {
	dirs := []Dir{{"src", 12, []Dir{{"lib", 4, nil}}}, {"docs", 3, nil}}
	open := ui.NewSet[string]()
	chosen := ""
	tt := ui.NewTester(func() { DirTree("Files", dirs, open, &chosen, DirTreeOptions{}) }, 400, 400)
	if tt.HasText("lib") || !tt.HasText("12") {
		t.Fatalf("start %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Expand src")
	// The rows a fold brings in are made by the same frame that opens
	// it, so they stand where they belong at once; what the fold owes
	// is the rows.
	if !open.Has("src") || !tt.HasText("lib") {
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
			s := ""
			DirTree("x", []Dir{{"a", -1, nil}}, ui.NewSet[string](), &s, DirTreeOptions{})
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
				cell.OnClick(func() {
					hits++
				})
			}},
		}},
		{Key: "f2", Name: "Sites", Folder: true, Count: 0, ShowCount: true},
	}
	open := ui.NewSet[string]()
	chosen := ""
	picked := ""
	opts := TreeOptions{Picked: func(key string) { picked = key }}
	tt := ui.NewTester(func() { Tree("Notes", items, open, &chosen, opts) }, 400, 400)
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
	// The leaf's choice reaches the host the frame it happens: a view
	// assembled once never re-reads the chosen pointer, so opening the note
	// is the callback's job, not the next frame's.
	if picked != "n2" {
		t.Errorf("picked %q, want n2", picked)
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
	// A folder row is Tap's business: the leaf hook stays where the last
	// leaf left it, so a host doesn't open a folder like a file.
	if picked != "n2" {
		t.Errorf("the folder picked %q", picked)
	}
	cues(t, before, sound.Toggle, sound.Select, sound.Select)
	panics(t, "twin keys", func() {
		render(func() {
			s := ""
			Tree("x", []Item{{Key: "a", Name: "1"}, {Key: "a", Name: "2"}}, ui.NewSet[string](), &s, TreeOptions{})
		})
	})
	panics(t, "no rows", func() {
		render(func() {
			s := ""
			Tree("x", nil, ui.NewSet[string](), &s, TreeOptions{})
		})
	})
}

// TestTreeStale checks the cursor when the chosen row is not on screen: the
// note was deleted, the folder shut, the filter moved on.
func TestTreeStale(t *testing.T) {
	items := []Item{{Key: "f1", Name: "Ports", Folder: true, Children: []Item{{Key: "n1", Name: "502"}}}}
	open := ui.NewSet[string]()
	// A choice that no longer has a row must sit the cursor on none. Leaving
	// it at zero makes the first row already selected, so the first click on
	// it changes nothing and answers nobody.
	chosen := "gone"
	tapped := ""
	tt := ui.NewTester(func() {
		Tree("Notes", items, open, &chosen, TreeOptions{Tap: func(key string) { tapped = key }})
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
	open := ui.NewSet[string]()
	chosen := ""
	tt := ui.NewTester(func() {
		Tree("Notes", nil, open, &chosen, TreeOptions{Empty: func() {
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
	items := []Item{{Key: "f1", Name: "Ports", Folder: true, Kids: true}, {Key: "n9", Name: "502"}}
	open := ui.NewSet[string]()
	chosen := ""
	tt := ui.NewTester(func() {
		Tree("Notes", items, open, &chosen, TreeOptions{})
	}, 400, 400)
	if _, ok := tt.Find("Expand 502"); ok {
		t.Fatal("a note row was given an arrow to open")
	}
	click(t, tt, "Expand Ports")
	if !open.Has("f1") || chosen != "" {
		t.Fatalf("kids fold: open %v, chose %q", open.Has("f1"), chosen)
	}
}

func TestJSONTree(t *testing.T) {
	var v any
	if err := json.Unmarshal([]byte(`{"name":"Ada","age":36,"tags":["x"],"ok":true,"none":null}`), &v); err != nil {
		t.Fatal(err)
	}
	th := ui.LightTheme()
	open := ui.NewSet[string]()
	tt := ui.NewTester(func() { JSONTree("Payload", v, open, JSONTreeOptions{}) }, 400, 400)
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
		render(func() { JSONTree("x", 3, ui.NewSet[string](), JSONTreeOptions{}) })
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
	tt := ui.NewTester(func() {
		KVTable("Server", pairs, KVTableOptions{})
	}, 500, 300)
	before := baseline()
	click(t, tt, "Copy Port")
	if tt.Clipboard() != "443" || !tt.FrameRequested() {
		t.Fatalf("copy: %q", tt.Clipboard())
	}
	th := ui.LightTheme()
	tt.Advance(500 * time.Millisecond)
	if !tinted(tt, find(t, tt, "Copy Port"), th.Success) {
		t.Error("no check after copying")
	}
	// The check holds 1.5 s, then crossfades back.
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() || tinted(tt, find(t, tt, "Copy Port"), th.Success) {
		t.Error("check did not turn back")
	}
	cues(t, before, sound.Pop)
	panics(t, "twin keys", func() {
		render(func() { KVTable("x", []Pair{{"a", "1"}, {"a", "2"}}, KVTableOptions{}) })
	})
}

func TestPropertyGrid(t *testing.T) {
	name, visible, size := "Box", false, 10.0
	tt := ui.NewTester(func() {
		PropertyGrid("Layer", []Property{{Name: "Name", Value: &name}, {Name: "Visible", Value: &visible},
			{Name: "Size", Value: &size, Min: 0, Max: 100}})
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
	if size != 11 {
		t.Errorf("size %v", size)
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
	open := ui.NewSet[string]()
	chosen := ""
	tt := ui.NewTester(func() {
		Tree("Notes", items, open, &chosen, TreeOptions{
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
	// A row is chosen as it is pressed, so the press that began the
	// drag took the row with it: what the drag owes is the value, not
	// a click it never was.
	if chosen != "n1" {
		t.Errorf("the drag left the choice at %q, want the row it carried", chosen)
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
	open := ui.NewSet[string]()
	chosen := ""
	tt := ui.NewTester(func() {
		Tree("Notes", items, open, &chosen, TreeOptions{
			Menu: func(key string) func(m *ui.Menu) {
				if key != "f1" {
					return nil
				}
				return func(m *ui.Menu) {
					m.Item("Rename").OnClick(func() {
						renamed = key
					})
					m.Separator()
					// A refused action is still named, only unpressable: saying
					// "no" by hiding the line leaves people hunting for it.
					m.Item("Delete").Disabled(true).OnClick(func() {
						removed = key
					})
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
	open := ui.NewSet[string]()
	chosen := ""
	tt := ui.NewTester(func() {
		Tree("Notes", items, open, &chosen, TreeOptions{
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

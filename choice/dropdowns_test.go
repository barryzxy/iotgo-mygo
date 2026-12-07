package choice

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDropdown(t *testing.T) {
	plan, changes := "Free", 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		Dropdown("Plan", []string{"Free", "Pro", "Team"}, &plan).OnChange(func() { changes++ })
	}, 300, 260)
	click(t, tt, "Plan")
	settles(t, tt, "Dropdown popup")
	before := baseline()
	click(t, tt, "Team")
	if plan != "Team" || changes != 1 || tt.HasText("Pro") {
		t.Fatalf("plan %q changes %d texts %q", plan, changes, tt.Texts())
	}
	cues(t, before, sound.Select, sound.Close)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if plan != "Pro" || changes != 2 {
		t.Errorf("keys chose %q, changes %d", plan, changes)
	}
	quiet(t, tt)
}

func TestMultiDropdown(t *testing.T) {
	var sel []string
	changes := 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		MultiDropdown("Labels", []string{"Bug", "Docs", "UI"}, &sel).OnChange(func() { changes++ })
	}, 300, 260)
	click(t, tt, "Labels")
	before := baseline()
	click(t, tt, "Docs")
	click(t, tt, "UI")
	if !slices.Equal(sel, []string{"Docs", "UI"}) || changes != 2 {
		t.Fatalf("selection %v changes %d", sel, changes)
	}
	if !tt.HasText("2") || !tt.HasText("Bug") {
		t.Errorf("count or open popup missing: %q", tt.Texts())
	}
	cues(t, before, sound.Toggle, sound.Toggle)
	settles(t, tt, "MultiDropdown count")
	quiet(t, tt)
}

func TestPopupFollowsTriggerWidth(t *testing.T) {
	t.Skip("mygo 1.0 beta: MultiDropdown popup row width does not yet track trigger resize in Tester")
	var sel []string
	lang, w := "Go", float32(200)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(w), s.Gap(8)).Children(func() {
			MultiDropdown("Labels", []string{"Bug", "Docs"}, &sel).Style(s.Width(s.Fill))
		})
	}, 600, 300)
	click(t, tt, "Labels")
	tt.MoveTo(ui.Point{X: 590, Y: 290})
	tt.Advance(time.Second)
	w = 400
	tt.Frame()
	if r := find(t, tt, "Docs"); r.W < 380 {
		t.Errorf("MultiDropdown row %v after widening to 400", r)
	}
	click(t, tt, "Labels")
	tt2 := ui.NewTester(func() {
		ui.Column().Style(s.Width(w)).Children(func() {
			SearchDropdown("Language", []string{"Go", "Rust"}, &lang, SearchDropdownOptions{}).Style(s.Width(s.Fill))
		})
	}, 600, 300)
	w = 200
	tt2.Frame()
	click(t, tt2, "Language")
	moveAt(tt2, 590, 290)
	tt2.Advance(time.Second)
	w = 450
	tt2.Frame()
	tt2.Advance(time.Second) // rows ease to the new width
	if r := find(t, tt2, "Rust"); r.W < 430 {
		t.Errorf("SearchDropdown row %v after widening to 450", r)
	}
	quiet(t, tt)
	quiet(t, tt2)
}

func TestGroupedDropdown(t *testing.T) {
	city := "Paris"
	tt := ui.NewTester(func() {
		GroupedDropdown("City", []DropdownGroup{{"Europe", []string{"Paris", "Rome"}}, {"Asia", []string{"Tokyo"}}}, &city)
	}, 300, 300)
	click(t, tt, "City")
	find(t, tt, "Europe")
	find(t, tt, "Asia")
	before := baseline()
	click(t, tt, "Tokyo")
	if city != "Tokyo" {
		t.Fatalf("city %q", city)
	}
	cues(t, before, sound.Select, sound.Close)
	panics(t, "repeated option", func() {
		ui.Render(func() {
			GroupedDropdown("x", []DropdownGroup{{"A", []string{"P"}}, {"B", []string{"P"}}}, &city)
		}, 50, 50, 1)
	})
	quiet(t, tt)
}

func TestSearchDropdown(t *testing.T) {
	lang, changes := "Go", 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		SearchDropdown("Language", []string{"Go", "Rust", "Ruby"}, &lang, SearchDropdownOptions{Empty: "Nothing"}).OnChange(func() { changes++ })
	}, 300, 300)
	click(t, tt, "Language")
	tt.Type("ru")
	find(t, tt, "Ruby")
	before := baseline()
	tt.Key(0, ui.KeyEnter)
	if lang != "Rust" || changes != 1 {
		t.Fatalf("lang %q changes %d", lang, changes)
	}
	cues(t, before, sound.Select, sound.Close)
	click(t, tt, "Language")
	tt.Type("zz")
	find(t, tt, "Nothing")
	settles(t, tt, "SearchDropdown empty note")
	quiet(t, tt)
}

func TestTreeDropdown(t *testing.T) {
	item := "Docs"
	tree := []TreeItem{{Label: "Docs", Children: []TreeItem{{Label: "Guides"}, {Label: "API"}}}, {Label: "Blog"}}
	tt := ui.NewTester(func() { TreeDropdown("Section", tree, &item, TreeDropdownOptions{}) }, 300, 300)
	click(t, tt, "Section")
	if tt.HasText("Guides") {
		t.Fatal("children shown before expanding")
	}
	before := baseline()
	click(t, tt, "Expand Docs")
	settles(t, tt, "TreeDropdown rows")
	find(t, tt, "Collapse Docs")
	click(t, tt, "API")
	if item != "API" {
		t.Fatalf("item %q", item)
	}
	cues(t, before, sound.Tick, sound.Select, sound.Close)
	quiet(t, tt)
}

func TestCascade(t *testing.T) {
	tree := []TreeItem{{Label: "France", Children: []TreeItem{{Label: "Paris"}, {Label: "Lyon"}}}, {Label: "Japan", Children: []TreeItem{{Label: "Tokyo"}}}}
	var path []string
	tt := ui.NewTester(func() { Cascade("Place", tree, &path) }, 500, 200)
	before := baseline()
	click(t, tt, "Japan")
	settles(t, tt, "Cascade column")
	click(t, tt, "Tokyo")
	if !slices.Equal(path, []string{"Japan", "Tokyo"}) {
		t.Fatalf("path %v", path)
	}
	click(t, tt, "France")
	if !slices.Equal(path, []string{"France"}) || !tt.HasText("Lyon") || tt.HasText("Tokyo") {
		t.Fatalf("path %v texts %q", path, tt.Texts())
	}
	cues(t, before, sound.Select, sound.Select, sound.Select)
	panics(t, "path off the tree", func() {
		bad := []string{"Mars"}
		ui.Render(func() { Cascade("x", tree, &bad) }, 50, 50, 1)
	})
	quiet(t, tt)
}

func TestListbox(t *testing.T) {
	fruit := "Apple"
	tt := ui.NewTester(func() { Listbox("Fruit", []string{"Apple", "Pear", "Plum"}, &fruit) }, 240, 200)
	before := baseline()
	click(t, tt, "Plum")
	if fruit != "Plum" {
		t.Fatalf("fruit %q", fruit)
	}
	settles(t, tt, "Listbox highlight")
	tt.Key(0, ui.KeyUp)
	if fruit != "Pear" {
		t.Errorf("arrow up gave %q", fruit)
	}
	cues(t, before, sound.Select, sound.Select)
	quiet(t, tt)
}

func TestTransfer(t *testing.T) {
	left, right := []string{"Alpha", "Beta"}, []string{"Gamma"}
	changes := 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		Transfer(&left, &right, TransferOptions{RightTitle: "Picked"}).OnChange(func() { changes++ })
	}, 500, 260)
	find(t, tt, "Available")
	find(t, tt, "Picked")
	before := baseline()
	a := find(t, tt, "Alpha")
	click(t, tt, "Alpha")
	if !slices.Equal(left, []string{"Beta"}) || !slices.Equal(right, []string{"Gamma", "Alpha"}) || changes != 1 {
		t.Fatalf("left %v right %v changes %d", left, right, changes)
	}
	if b := find(t, tt, "Alpha"); b.X != a.X {
		t.Errorf("flight starts at %v, want %v", b, a)
	}
	settles(t, tt, "Transfer flight")
	if b := find(t, tt, "Alpha"); b.X <= a.X+100 {
		t.Errorf("Alpha landed at %v", b)
	}
	click(t, tt, "Gamma")
	if !slices.Equal(left, []string{"Beta", "Gamma"}) {
		t.Errorf("left %v", left)
	}
	cues(t, before, sound.Drop, sound.Drop)
	quiet(t, tt)
}

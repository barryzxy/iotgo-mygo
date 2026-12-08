package navigation

import (
	"fmt"
	"slices"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestTabsSlide(t *testing.T) {
	names := []string{"One", "Two", "Three"}
	for name, build := range map[string]func(*int) ui.Element{
		"UnderlineTabs": func(a *int) ui.Element {
			return UnderlineTabs("Tabs", names, a, UnderlineTabsOptions{})
		},
		"PillTabs": func(a *int) ui.Element { return PillTabs("Tabs", names, a, PillTabsOptions{}) },
		"VerticalTabs": func(a *int) ui.Element {
			return VerticalTabs("Tabs", names, a, VerticalTabsOptions{})
		},
	} {
		active := 0
		tt := ui.NewTester(func() { build(&active) }, 500, 300)
		before := baseline()
		click(t, tt, "Two")
		if active != 1 || !tt.Animating() {
			t.Errorf("%s: active %d, sliding %v", name, active, tt.Animating())
		}
		settles(t, tt, name)
		key := ui.KeyRight
		if name == "VerticalTabs" {
			key = ui.KeyDown
		}
		tt.Key(0, key)
		tt.Frame()
		if active != 2 {
			t.Errorf("%s: key moved to %d", name, active)
		}
		cues(t, before, sound.Select, sound.Select)
	}
}

func TestClosableTabs(t *testing.T) {
	names, active := []string{"A", "B", "C"}, 1
	tt := ui.NewTester(func() {
		ClosableTabs("Files", &names, &active, ClosableTabsOptions{})
	}, 700, 100)
	// The engine owns the selected index now, so drive it with clicks rather than
	// writing *active between steps.
	click(t, tt, "A")
	if active != 0 {
		t.Errorf("pick A: active %d", active)
	}
	click(t, tt, "B")
	settles(t, tt, "picked")
	before := baseline()
	click(t, tt, "Close C")
	if !slices.Equal(names, []string{"A", "B"}) || active != 1 {
		t.Errorf("close C: %v, active %d", names, active)
	}
	click(t, tt, "Close B")
	if !slices.Equal(names, []string{"A"}) || active != 0 {
		t.Errorf("close the active last: %v, active %d", names, active)
	}
	click(t, tt, "New tab")
	if !slices.Equal(names, []string{"A", "Untitled 2"}) || active != 1 {
		t.Errorf("add: %v, active %d", names, active)
	}
	cues(t, before, sound.Close, sound.Close, sound.Pop, sound.Select)
	settles(t, tt, "added")
	click(t, tt, "Close A")
	settles(t, tt, "closed A")
	click(t, tt, "Close Untitled 2")
	if len(names) != 0 || active != -1 {
		t.Errorf("close all: %v, active %d", names, active)
	}
	settles(t, tt, "ClosableTabs")
	twins, a := []string{"A", "A"}, 0
	render(func() { ClosableTabs("x", &twins, &a, ClosableTabsOptions{}) })
}

func TestScrollTabs(t *testing.T) {
	var names []string
	for i := range 20 {
		names = append(names, fmt.Sprintf("Tab %d", i+1))
	}
	active := 0
	tt := ui.NewTester(func() {
		ScrollTabs("Tabs", names, &active, ScrollTabsOptions{})
	}, 400, 100)
	settles(t, tt, "ScrollTabs")
	click(t, tt, "Tab 2")
	if active != 1 {
		t.Errorf("pick: active %d", active)
	}
	settles(t, tt, "picked")
	// The viewport clips a scrolled-out tab, so the visible width is what moves:
	// Find reports the whole box however far out of view it is, and once the
	// keyboard focuses a tab its tooltip carries the same name and comes first.
	shows := func() float32 {
		info, ok := tt.AccessByRole(ui.RoleTab, "Tab 1")
		if !ok {
			t.Fatalf("Tab 1 is not in the tree")
		}
		return info.Bounds.W
	}
	first := shows()
	before := baseline()
	click(t, tt, "Scroll forward")
	settles(t, tt, "scrolling")
	if shows() >= first {
		t.Error("the tabs did not scroll")
	}
	click(t, tt, "Scroll back")
	settles(t, tt, "scrolling back")
	if shows() != first {
		t.Error("the tabs did not scroll back")
	}
	cues(t, before, sound.Tap, sound.Tap)
	width := shows()
	click(t, tt, "Tab 1")
	tt.Key(0, ui.KeyEnd)
	settles(t, tt, "End")
	tt.Key(0, ui.KeyHome)
	settles(t, tt, "Home")
	if active != 0 || shows() != width {
		t.Errorf("Home: active %d, Tab 1 shows %v of %v", active, shows(), width)
	}
}

package navigation

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The exported names keep the engine's order.
func TestTabBarNamesMap(t *testing.T) {
	for l, want := range []tabLook{lookLine, lookBar, lookCard, lookSegment, lookHighlight} {
		if tabLook(l) != want {
			t.Errorf("TabLook %d maps to %d, want %d", l, tabLook(l), want)
		}
	}
	for s, want := range []tabSize{sizeMedium, sizeSmall, sizeLarge} {
		if tabSize(s) != want {
			t.Errorf("TabSize %d maps to %d, want %d", s, tabSize(s), want)
		}
	}
	for f, want := range []tabFlow{flowScroll, flowWrap, flowNone} {
		if tabFlow(f) != want {
			t.Errorf("TabOverflow %d maps to %d, want %d", f, tabFlow(f), want)
		}
	}
}

// An item's icon name resolves only when set.
func TestBarItems(t *testing.T) {
	items := barItems([]TabItem{{Label: "One", Icon: "x"}, {Label: "Two"}})
	if items[0].Icon == nil || items[1].Icon != nil {
		t.Errorf("icons: first %v, second %v", items[0].Icon != nil, items[1].Icon != nil)
	}
	panics(t, "an unknown icon", func() { barItems([]TabItem{{Label: "One", Icon: "not-an-icon"}}) })
}

// The bar reports switches, closes and adds.
func TestTabBarEvents(t *testing.T) {
	selected, picked, closed, added := 0, -1, -1, 0
	tt := ui.NewTester(func(c *ui.Context) {
		TabBar(c, &selected, []TabItem{{Label: "One"}, {Label: "Two"}, {Label: "Three"}}, TabBarOptions{
			Look: TabLookCard, Overflow: TabOverflowNone, Closable: true, Addable: true,
			Changed: func(i int) { picked = i }, Closed: func(i int) { closed = i },
			Added: func() { added++ },
		})
	}, 500, 100)
	click(t, tt, "Two")
	if selected != 1 || picked != 1 {
		t.Errorf("pick Two: selected %d, callback %d", selected, picked)
	}
	click(t, tt, "Close Three")
	if closed != 2 || selected != 1 {
		t.Errorf("close Three: closed %d, selected %d", closed, selected)
	}
	click(t, tt, "Add tab")
	if added != 1 {
		t.Errorf("add ran %d times, want once", added)
	}
}

// A vetoed switch leaves *selected and reports nothing.
func TestTabBarBeforeLeave(t *testing.T) {
	selected, picked := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		TabBar(c, &selected, []TabItem{{Label: "One"}, {Label: "Two"}}, TabBarOptions{
			Overflow: TabOverflowNone, BeforeLeave: func(from, to int) bool { return from == to },
			Changed: func(int) { picked++ },
		})
	}, 400, 100)
	click(t, tt, "Two")
	if selected != 0 || picked != 0 {
		t.Errorf("vetoed switch: selected %d, changed %d", selected, picked)
	}
}

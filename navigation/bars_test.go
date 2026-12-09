package navigation

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

var dests = []NavItem{{"Inbox", "inbox"}, {"Drafts", "file-text"}, {"Sent", "send"}}

func TestNavbar(t *testing.T) {
	active := 0
	tt := ui.NewTester(func() {
		Navbar("iotgo-mygo", []string{"Home", "Docs", "Blog"}, &active, func() { button.Ghost("Sign in") })
	}, 700, 120)
	find(t, tt, "Sign in")
	before := baseline()
	click(t, tt, "Docs")
	if active != 1 || !tt.Animating() {
		t.Errorf("active %d, sliding %v", active, tt.Animating())
	}
	cues(t, before, sound.Tap)
	settles(t, tt, "Navbar")
	panics(t, "no links", func() { render(func() { a := 0; Navbar("x", nil, &a, nil) }) })
}

func TestTopBar(t *testing.T) {
	backs := 0
	var back ui.Element
	tt := ui.NewTester(func() {
		_, back = TopBar("Inbox", TopBarOptions{}, nil)
		// OnClick replaces, so a host that wires its own action re-states the tap
		// cue with kit.Click rather than losing the button's sound.
		kit.Click(back, sound.Tap, func() { backs++ })
	}, 500, 100)
	before := baseline()
	click(t, tt, "Back")
	if backs != 1 {
		t.Errorf("back clicks %d", backs)
	}
	cues(t, before, sound.Tap)
	settles(t, tt, "TopBar")
	// TopBar takes the title as a value, so it renders once; the cross-fade shows
	// on the first paint rather than on a host re-write the view never re-reads.
	if !tt.HasText("Inbox") {
		t.Errorf("title missing: %q", tt.Texts())
	}
}

func TestSideNavAndRail(t *testing.T) {
	for name, build := range map[string]func(*int) ui.Element{
		"SideNav":    func(a *int) ui.Element { return SideNav("Mail", dests, a) },
		"NavRail":    func(a *int) ui.Element { return NavRail("Mail", dests, a) },
		"BottomTabs": func(a *int) ui.Element { return BottomTabs("Mail", dests, a) },
	} {
		active := 0
		tt := ui.NewTester(func() { build(&active) }, 500, 400)
		before := baseline()
		click(t, tt, "Sent")
		if active != 2 || !tt.Animating() {
			t.Errorf("%s: active %d, moving %v", name, active, tt.Animating())
		}
		cues(t, before, sound.Select)
		settles(t, tt, name)
	}
	panics(t, "bad icon", func() { render(func() { a := 0; SideNav("x", []NavItem{{"A", "no-such-icon"}}, &a) }) })
}

func TestCollapsibleNav(t *testing.T) {
	active, open := 0, true
	tt := ui.NewTester(func() { CollapsibleNav("Mail", dests, &active, &open, CollapsibleNavOptions{}) }, 500, 400)
	wide := find(t, tt, "Mail").W
	before := baseline()
	click(t, tt, "Collapse")
	settles(t, tt, "folding")
	if open || find(t, tt, "Mail").W >= wide/2 {
		t.Errorf("open %v, width %v of %v", open, find(t, tt, "Mail").W, wide)
	}
	rows := []ui.Rect{find(t, tt, "Expand"), find(t, tt, "Inbox"), find(t, tt, "Drafts"), find(t, tt, "Sent")}
	for i := 2; i < len(rows); i++ {
		if a, b := rows[i-1].Y-rows[i-2].Y, rows[i].Y-rows[i-1].Y; a != b || rows[i].H != rows[0].H {
			t.Errorf("collapsed rows uneven: %v", rows)
		}
	}
	click(t, tt, "Expand")
	settles(t, tt, "unfolding")
	if !open || find(t, tt, "Mail").W != wide {
		t.Errorf("open %v, width %v", open, find(t, tt, "Mail").W)
	}
	cues(t, before, sound.Toggle, sound.Toggle)
}

func TestBackLink(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		kit.Click(BackLink("All posts"), sound.Tap, func() {
			clicks++
		})
	}, 300, 100)
	r := find(t, tt, "All posts")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	if !tt.Animating() {
		t.Error("the arrow did not nudge")
	}
	before := baseline()
	click(t, tt, "All posts")
	if clicks != 1 {
		t.Errorf("clicks %d", clicks)
	}
	cues(t, before, sound.Tap)
}

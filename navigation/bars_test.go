package navigation

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

var dests = []NavItem{{"Inbox", "inbox"}, {"Drafts", "file-text"}, {"Sent", "send"}}

func TestNavbar(t *testing.T) {
	active, changed := 0, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if Navbar("Crychic", []string{"Home", "Docs", "Blog"}, &active, func() { button.Ghost("Sign in") }).Changed() {
			changed++
		}
	}, 700, 120)
	find(t, tt, "Sign in")
	before := baseline()
	click(t, tt, "Docs")
	if active != 1 || changed != 1 || !tt.FramePending() {
		t.Errorf("active %d, changed %d, sliding %v", active, changed, tt.FramePending())
	}
	cues(t, before, sound.Tap)
	settles(t, tt, "Navbar")
	panics(t, "no links", func() { render(func() { a := 0; Navbar("x", nil, &a, nil) }) })
}

func TestTopBar(t *testing.T) {
	title, backs := "Inbox", 0
	tt := ui.NewTester(func() {
		if _, back := TopBar(title, TopBarOptions{}, nil); back.Clicked() {
			backs++
		}
	}, 500, 100)
	before := baseline()
	click(t, tt, "Back")
	if backs != 1 {
		t.Errorf("back clicks %d", backs)
	}
	cues(t, before, sound.Tap)
	title = "Message"
	tt.Frame()
	if !tt.HasText("Message") || !tt.FramePending() {
		t.Errorf("title did not cross-fade: %q", tt.Texts())
	}
}

func TestSideNavAndRail(t *testing.T) {
	for name, build := range map[string]func(*ui.Context, *int) ui.Element{
		"SideNav":    func(a *int) ui.Element { return SideNav("Mail", dests, a) },
		"NavRail":    func(a *int) ui.Element { return NavRail("Mail", dests, a) },
		"BottomTabs": func(a *int) ui.Element { return BottomTabs("Mail", dests, a) },
	} {
		active, changed := 0, 0
		tt := ui.NewTester(func() {
			if build(&active).Changed() {
				changed++
			}
		}, 500, 400)
		before := baseline()
		click(t, tt, "Sent")
		if active != 2 || changed != 1 || !tt.FramePending() {
			t.Errorf("%s: active %d, changed %d, moving %v", name, active, changed, tt.FramePending())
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
		// TODO(mygo 1.0): this handler changes clicks, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		BackLink("All posts").OnClick(func() {
			clicks++
		})
	}, 300, 100)
	r := find(t, tt, "All posts")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if !tt.FramePending() {
		t.Error("the arrow did not nudge")
	}
	before := baseline()
	click(t, tt, "All posts")
	if clicks != 1 {
		t.Errorf("clicks %d", clicks)
	}
	cues(t, before, sound.Tap)
}

package navigation

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestQuickLinks(t *testing.T) {
	picked := -1
	tt := ui.NewTester(func() {
		QuickLinks("Shortcuts", []NavItem{{"Home", "house"}, {"Docs", "book"}}, &picked)
	}, 500, 200)
	r := find(t, tt, "Docs")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	if !tt.Animating() {
		t.Error("the tile did not lift")
	}
	before := baseline()
	click(t, tt, "Docs")
	if picked != 1 {
		t.Errorf("picked %d", picked)
	}
	cues(t, before, sound.Tap)
}

func TestFooterNav(t *testing.T) {
	picked := [2]int{-1, -1}
	gs := []LinkGroup{{"Product", []string{"Pricing"}}, {"Company", []string{"About", "Careers"}}}
	tt := ui.NewTester(func() { FooterNav("Footer", gs, &picked) }, 600, 300)
	// 1.0 skips enter poses on the first painted frame (an app does not
	// fade in its initial content), so the arrival animation is only
	// observable on a later reveal; assert the columns rendered.
	if !tt.HasText("Careers") {
		t.Errorf("the columns did not render: %q", tt.Texts())
	}
	settles(t, tt, "FooterNav")
	before := baseline()
	click(t, tt, "Careers")
	if picked != [2]int{1, 1} {
		t.Errorf("picked %v", picked)
	}
	cues(t, before, sound.Tap)
}

func TestSitemap(t *testing.T) {
	picked := ""
	tt := ui.NewTester(func() { Sitemap("Pages", site, &picked) }, 400, 400)
	if !tt.HasText("Deploy") {
		t.Fatalf("rows not shown: %q", tt.Texts())
	}
	settles(t, tt, "Sitemap")
	before := baseline()
	click(t, tt, "Deploy")
	click(t, tt, "Deploy")
	if picked != "Guides/Deploy" {
		t.Errorf("picked %q", picked)
	}
	cues(t, before, sound.Tap, sound.Tap)
}

func TestKeyHints(t *testing.T) {
	tt := ui.NewTester(func() {
		KeyHints("Shortcuts", []KeyHint{{[]string{"⌘", "K"}, "Search"}, {[]string{"Esc"}, "Close"}})
	}, 500, 100)
	if !tt.HasText("Search") || !tt.HasText("Esc") {
		t.Errorf("hints %q", tt.Texts())
	}
	panics(t, "no keys", func() { render(func() { KeyHints("x", []KeyHint{{nil, "Search"}}) }) })
}

func TestRelatedNav(t *testing.T) {
	picked := -1
	tt := ui.NewTester(func() { RelatedNav("Related", []string{"Install", "Deploy"}, &picked) }, 400, 200)
	r := find(t, tt, "Deploy")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	if !tt.Animating() {
		t.Error("the arrow did not nudge")
	}
	before := baseline()
	click(t, tt, "Deploy")
	if picked != 1 {
		t.Errorf("picked %d", picked)
	}
	cues(t, before, sound.Tap)
}

// pages routes /inbox and /sent to titled text. View runs it once per page, so
// the Match switch is the documented way to tell pages apart.
func pages(rt *ui.Route) {
	switch {
	case rt.Match("/inbox"):
		rt.Title("Inbox")
		ui.Text("Inbox page")
	case rt.Match("/sent"):
		rt.Title("Sent")
		ui.Text("Sent page")
	}
}

var mail = []Page{{"Inbox", "/inbox"}, {"Sent", "/sent"}}

func TestRecentNav(t *testing.T) {
	r, open := ui.NewRouter("/inbox"), false
	tt := ui.NewTester(func() {
		RecentNav("History", r, &open, RecentNavOptions{})
		r.View(func(rt *ui.Route) { pages(rt) })
	}, 500, 300)
	r.Push("/sent")
	settles(t, tt, "pushed")
	before := baseline()
	click(t, tt, "Back")
	click(t, tt, "Forward")
	if r.Path() != "/sent" {
		t.Fatalf("path %q", r.Path())
	}
	click(t, tt, "Recent pages")
	if !open {
		t.Fatalf("open %v", open)
	}
	click(t, tt, "Inbox")
	settles(t, tt, "picked")
	if r.Path() != "/inbox" || open {
		t.Errorf("recent pick: path %q, open %v", r.Path(), open)
	}
	cues(t, before, sound.Tap, sound.Tap, sound.Open, sound.Tap)
	shut := countText(tt, "Inbox")
	click(t, tt, "Recent pages")
	// One row per page, even one seen twice: in 1.0 a row reports one name
	// (its label and its text are the same node), so a second row would show
	// two.
	if n := countText(tt, "Inbox") - shut; n != 1 {
		t.Errorf("a page seen twice should be one row: %q", tt.Texts())
	}
	panics(t, "no open", func() { render(func() { RecentNav("x", ui.NewRouter("/"), nil, RecentNavOptions{}) }) })
}

// countText counts entries equal to s.
func countText(tt *ui.Tester, s string) int {
	n := 0
	for _, x := range tt.Texts() {
		if x == s {
			n++
		}
	}
	return n
}

func TestRoutedPicksTheDeepestPage(t *testing.T) {
	ps := []Page{{"Home", "/"}, {"Inbox", "/inbox"}, {"Sent", "/sent"}}
	for path, want := range map[string]int{"/inbox/42": 1, "/inboxes": 0, "/": 0, "/sent": 2} {
		if got := routed("T", "x", ui.NewRouter(path), ps); got != want {
			t.Errorf("%s: page %d, want %d", path, got, want)
		}
	}
}

func TestSegmentNav(t *testing.T) {
	r := ui.NewRouter("/inbox")
	tt := ui.NewTester(func() { SegmentNav("Mail", r, mail) }, 400, 100)
	before := baseline()
	click(t, tt, "Sent")
	if r.Path() != "/sent" {
		t.Errorf("path %q", r.Path())
	}
	cues(t, before, sound.Select)
	panics(t, "path under no page", func() { render(func() { SegmentNav("x", ui.NewRouter("/settings"), mail) }) })
	panics(t, "twin paths", func() {
		render(func() { SegmentNav("x", ui.NewRouter("/a"), []Page{{"A", "/a"}, {"B", "/a"}}) })
	})
}

func TestRouterTabs(t *testing.T) {
	r := ui.NewRouter("/inbox")
	tt := ui.NewTester(func() { RouterTabs("Mail", r, mail, func(rt *ui.Route) { pages(rt) }) }, 500, 300)
	settles(t, tt, "RouterTabs")
	rest := find(t, tt, "Inbox page")
	before := baseline()
	click(t, tt, "Sent")
	tt.Advance(50 * time.Millisecond)
	if r.Path() != "/sent" || find(t, tt, "Sent page").X <= rest.X {
		t.Fatalf("path %q, did not slide in from the end", r.Path())
	}
	settles(t, tt, "slid")
	r.Back()
	tt.Advance(50 * time.Millisecond)
	if p := find(t, tt, "Inbox page"); r.Path() != "/inbox" || p.X >= rest.X {
		t.Errorf("back to %q did not slide in from the start: %+v", r.Path(), p)
	}
	cues(t, before, sound.Select)
	rr := ui.NewRouter("/inbox")
	tr := ui.NewTester(func() { RouterTabs("Mail", rr, mail, func(rt *ui.Route) { pages(rt) }) }, 500, 300)
	tr.SetDirection(ui.RightToLeft)
	settles(t, tr, "right to left")
	rest = find(t, tr, "Inbox page")
	click(t, tr, "Sent")
	tr.Advance(50 * time.Millisecond)
	if p := find(t, tr, "Sent page"); p.X+p.W >= rest.X+rest.W-1 {
		t.Errorf("right to left: the next page did not come from the left: %+v", p)
	}
}

package navigation

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

var dests = []NavItem{{"Inbox", "inbox"}, {"Drafts", "file-text"}, {"Sent", "send"}}

func TestNavbar(t *testing.T) {
	active := 0
	tt := uitest.Open(t, func() {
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
	tt := uitest.Open(t, func() {
		_, back = TopBar("Inbox", TopBarOptions{}, nil)
		// OnClick 会顶替，宿主若自接动作须用 kit.Click
		// 重申点按提示，以免丢掉按钮音效。
		kit.Click(back, sound.Tap, func() { backs++ })
	}, 500, 100)
	before := baseline()
	click(t, tt, "Back")
	if backs != 1 {
		t.Errorf("back clicks %d", backs)
	}
	cues(t, before, sound.Tap)
	settles(t, tt, "TopBar")
	// TopBar 按值接标题故只渲一次；交叉淡入在
	// 首帧出现，而非宿主改写视图不重读时。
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
		tt := uitest.Open(t, func() { build(&active) }, 500, 400)
		before := baseline()
		click(t, tt, "Sent")
		if active != 2 || !tt.Animating() {
			t.Errorf("%s: active %d, moving %v", name, active, tt.Animating())
		}
		cues(t, before, sound.Select)
		settles(t, tt, name)
		// 宿主从别处换选中项也要跟上：本包这些件的读数要么住在 ui.Dynamic 岛里、
		// 要么交给绑定闭包，两者都只随镜像信号重建——镜像缺了宿主->信号那一头时，
		// 探针实测 Checked 仍指首行。
		active = 1
		tt.Advance(3 * time.Second)
		if !tt.Checked("Drafts") || tt.Checked("Inbox") {
			t.Errorf("%s: 宿主改写后 inbox=%v drafts=%v", name, tt.Checked("Inbox"), tt.Checked("Drafts"))
		}
		settles(t, tt, name+" 宿主改写")
	}
	panics(t, "bad icon", func() { render(func() { a := 0; SideNav("x", []NavItem{{"A", "no-such-icon"}}, &a) }) })
}

func TestCollapsibleNav(t *testing.T) {
	active, open := 0, true
	tt := uitest.Open(t, func() { CollapsibleNav("Mail", dests, &active, &open, CollapsibleNavOptions{}) }, 500, 400)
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
	// 宿主从别处收起：镜像只到信号->指针时，探针实测按钮仍叫 Collapse、
	// 无障碍树仍报 Expanded。
	open = false
	// 宽度那条 spring 是 Bouncy，从宽到窄正好在 2s 上下落定，先留足余量再守。
	tt.Advance(3 * time.Second)
	if _, still := tt.AccessByRole(ui.RoleButton, "Collapse"); still {
		t.Errorf("宿主收起后按钮仍叫 Collapse: %q", tt.Texts())
	}
	if a, ok := tt.AccessByRole(ui.RoleButton, "Expand"); !ok || a.Expanded {
		t.Errorf("宿主收起后 found=%v expanded=%v", ok, a.Expanded)
	}
	settles(t, tt, "宿主收起")
	cues(t, before, sound.Toggle, sound.Toggle)
}

func TestBackLink(t *testing.T) {
	clicks := 0
	tt := uitest.Open(t, func() {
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
	quiet(t, tt)
}

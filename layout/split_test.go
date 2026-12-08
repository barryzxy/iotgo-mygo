package layout

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// paneMin is the floor every pane keeps: the kernel reads it from the theme
// as Space(10), which is 40 DIPs at the tester's default scale. It lives in
// the test because the kernel owns the number, not this package.
const paneMin = 40

func TestSplitPaneDrags(t *testing.T) {
	size, changes := float32(100), 0
	tt := ui.NewTester(func() {
		SplitPane(&size, func() { ui.Text("Left") }, func() { ui.Text("Right") }).
			OnChange(func() { changes++ }).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 400, 200)
	cues := fresh(sound.Tick)
	movePtr(tt, 100, 100)
	pressPtr(tt, 100, 100)
	movePtr(tt, 130, 100)
	movePtr(tt, 154, 100)
	releasePtr(tt, 154, 100)
	// The line follows the pointer from where it was grabbed. A split makes no
	// cue: a drag commits nothing until the pointer lets go, which a face that
	// returns the kernel's split cannot see.
	if size != 154 || changes == 0 || count(sound.Tick) != cues {
		t.Errorf("size %v, changes %d, cues %d", size, changes, count(sound.Tick)-cues)
	}
	if x := find(t, tt, "Right").X; x < 154 {
		t.Errorf("right pane at %v", x)
	}
	movePtr(tt, 154, 100)
	pressPtr(tt, 154, 100)
	movePtr(tt, 100, 100)
	movePtr(tt, -50, 100)
	releasePtr(tt, -50, 100)
	if size != paneMin {
		t.Errorf("size %v, want clamp to %d", size, paneMin)
	}
	panics(t, "nil size", func() { ui.Render(func() { SplitPane(nil, nil, nil) }, 10, 10, 1) })
	quiet(t, tt)
}

func TestSplitStackDrags(t *testing.T) {
	size := float32(80)
	tt := ui.NewTester(func() {
		SplitStack(&size, func() { ui.Text("Top") }, func() { ui.Text("Bottom") }).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 300, 300)
	cues := fresh(sound.Tick)
	movePtr(tt, 150, 80)
	pressPtr(tt, 150, 80)
	movePtr(tt, 150, 120)
	movePtr(tt, 150, 144)
	releasePtr(tt, 150, 144)
	if size != 144 || count(sound.Tick) != cues {
		t.Errorf("size %v, cues %d", size, count(sound.Tick)-cues)
	}
	movePtr(tt, 150, 144)
	pressPtr(tt, 150, 144)
	movePtr(tt, 150, 400)
	movePtr(tt, 150, 600)
	releasePtr(tt, 150, 600)
	// The line is one DIP, the handle lies over it, so the lower pane
	// is pushed no further than the room less the line and its own floor.
	if want := 300 - 1 - float32(paneMin); size != want {
		t.Errorf("size %v, want clamp to %v", size, want)
	}
	quiet(t, tt)
}

// splitPanes are two named boxes, so a test can read the panes' own rects
// instead of the box of some text inside them.
func splitPanes() (first, second func()) {
	return func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("First") }, func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("Second") }
}

func TestSplitPaneKeepsChainedLimits(t *testing.T) {
	size := float32(300)
	tt := ui.NewTester(func() {
		first, second := splitPanes()
		// TODO(mygo 1.0): SplitLimits is a split's .Limits in 1.0, called before Style
		SplitPane(&size, first, second).
			Limits(ui.SplitLimits{FirstMin: 180, SecondMin: 360}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 900, 200)
	// SplitLimits only answers a split, so a face that wrapped the kernel's
	// in a box would swallow it and leave the divider free to run to 40.
	movePtr(tt, 302, 100)
	pressPtr(tt, 302, 100)
	movePtr(tt, 200, 100)
	movePtr(tt, 50, 100)
	if size != 180 {
		t.Errorf("dragged past first's minimum, size %v, want 180", size)
	}
	// The pointer went 234 DIPs past the divider and the overshoot was kept,
	// so a second grab starts from where the divider stands.
	releasePtr(tt, 50, 100)
	movePtr(tt, 182, 100)
	pressPtr(tt, 182, 100)
	movePtr(tt, 890, 100)
	if size != 539 {
		t.Errorf("dragged past second's minimum, size %v, want 900-1-360", size)
	}
	releasePtr(tt, 890, 100)
	if x := find(t, tt, "Second").X; x != 540 {
		t.Errorf("second pane at %v, want 540", x)
	}
	quiet(t, tt)
}

func TestSplitPaneDoubleClickResets(t *testing.T) {
	size := float32(300)
	tt := ui.NewTester(func() {
		first, second := splitPanes()
		// TODO(mygo 1.0): SplitReset is a split's .Reset in 1.0, called before Style
		SplitPane(&size, first, second).Reset(220).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 800, 200)
	tt.PressButton(point(302, 100), 0, 2)
	if size != 220 {
		t.Errorf("double-clicked: size %v, want the reset size, 220", size)
	}
	quiet(t, tt)
}

func TestSplitPaneDividerTakesKeys(t *testing.T) {
	size := float32(300)
	tt := ui.NewTester(func() {
		first, second := splitPanes()
		SplitPane(&size, first, second).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 800, 200)
	tt.ClickAt(point(302, 100))
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if size != 320 {
		t.Errorf("Right twice from 300: size %v, want 320", size)
	}
	info, ok := tt.AccessByRole(ui.RoleSplitter, "")
	if !ok {
		t.Fatal("the divider is not a splitter for assistive technology")
	}
	if info.Now != 320 || info.Step != 10 {
		t.Errorf("the divider reads %v stepping %v, want 320 stepping 10", info.Now, info.Step)
	}
	quiet(t, tt)
}

func TestSplitPanePercentShares(t *testing.T) {
	share := float32(25)
	tt := ui.NewTester(func() {
		first, second := splitPanes()
		SplitPanePercent(&share, first, second).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 400, 200)
	if x := find(t, tt, "Second").X; x < 95 || x > 105 {
		t.Errorf("a quarter of 400: second pane at %v, want about 100", x)
	}
	movePtr(tt, 102, 100)
	pressPtr(tt, 102, 100)
	movePtr(tt, 202, 100)
	releasePtr(tt, 202, 100)
	// A 100 DIP drag across 400 is a quarter of the room, so the
	// share moves by twenty-five points; as DIPs it would say 200.
	if share <= 25 || share >= 100 {
		t.Errorf("dragged right 100 DIPs: share %v, want about 50 percent", share)
	}
	bad := float32(-1)
	panics(t, "negative share", func() {
		ui.Render(func() { SplitPanePercent(&bad, nil, nil) }, 10, 10, 1)
	})
	quiet(t, tt)
}

func TestSplitStackPercentShares(t *testing.T) {
	share := float32(25)
	tt := ui.NewTester(func() {
		first, second := splitPanes()
		SplitStackPercent(&share, first, second).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 300, 400)
	if y := find(t, tt, "Second").Y; y < 95 || y > 105 {
		t.Errorf("a quarter of 400: second pane at %v, want about 100", y)
	}
	// The room grows, the share holds: *share stays a percentage and both
	// panes take the extra, which is what a face over ui.SplitVertical gives.
	tt.Resize(300, 800)
	if y := find(t, tt, "Second").Y; y < 195 || y > 205 {
		t.Errorf("a quarter of 800: second pane at %v, want about 200", y)
	}
	if share != 25 {
		t.Errorf("resizing changed the share to %v", share)
	}
	movePtr(tt, 150, 200)
	pressPtr(tt, 150, 200)
	movePtr(tt, 150, 300)
	releasePtr(tt, 150, 300)
	// A 100 DIP drag across 800 is an eighth of the room, so the
	// share moves twelve and a half points, not 100.
	if share <= 25 || share >= 100 {
		t.Errorf("dragged down 100 DIPs: share %v, want about 37 percent", share)
	}
	panics(t, "nil share", func() {
		ui.Render(func() { SplitStackPercent(nil, nil, nil) }, 10, 10, 1)
	})
	quiet(t, tt)
}

func TestSidebarLayoutToggles(t *testing.T) {
	open, changes := true, 0
	tt := ui.NewTester(func() {
		SidebarLayout(&open, func() { ui.Text("Side") }, func() { ui.Text("Main") }).
			OnChange(func() { changes++ })
	}, 600, 300)
	before, toggles := find(t, tt, "Main").X, fresh(sound.Toggle)
	if err := tt.Click("Toggle sidebar"); err != nil {
		t.Fatal(err)
	}
	if open || changes != 1 || count(sound.Toggle) != toggles+1 {
		t.Errorf("open %v, changes %d, toggles %d", open, changes, count(sound.Toggle)-toggles)
	}
	tt.Advance(80 * time.Millisecond)
	mid := find(t, tt, "Main").X
	settles(t, tt, "SidebarLayout width")
	if after := find(t, tt, "Main").X; !(before > mid && mid > after) {
		t.Errorf("main did not slide: %v, %v, %v", before, mid, after)
	}
	panics(t, "nil open", func() { ui.Render(func() { SidebarLayout(nil, nil, nil) }, 10, 10, 1) })
	quiet(t, tt)
}

func TestSplitPaneStillPressIsNoChange(t *testing.T) {
	size, changes := float32(100), 0
	tt := ui.NewTester(func() {
		SplitPane(&size, func() { ui.Text("Left") }, func() { ui.Text("Right") }).
			OnChange(func() { changes++ }).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 400, 200)
	for range 3 {
		movePtr(tt, 100, 100)
		pressPtr(tt, 100, 100)
		tt.Frame()
		releasePtr(tt, 100, 100)
	}
	if size != 100 || changes != 0 {
		t.Errorf("still presses: size %v, %d changes", size, changes)
	}
	quiet(t, tt)
}

func TestSplitPaneNarrowKeepsMinimum(t *testing.T) {
	size := float32(paneMin)
	tt := ui.NewTester(func() {
		SplitPane(&size, func() {}, func() {}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 60, 100)
	movePtr(tt, 40, 50)
	pressPtr(tt, 40, 50)
	movePtr(tt, 50, 50)
	releasePtr(tt, 50, 50)
	if size != paneMin {
		t.Errorf("size %v, want %d", size, paneMin)
	}
	quiet(t, tt)
}

func TestSplitStackKeepsCallerKey(t *testing.T) {
	order, ids := []string{"a", "b"}, map[string]uint64{}
	sizes := map[string]*float32{"a": new(float32(60)), "b": new(float32(60))}
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			for _, k := range order {
				ids[k] = SplitStack(sizes[k], func() {}, func() {}).Key(k).ID()
			}
		})
	}, 300, 300)
	a, b := ids["a"], ids["b"]
	order = []string{"b", "a"}
	tt.Frame()
	if ids["a"] != a || ids["b"] != b {
		t.Errorf("ids moved with order: a %d→%d, b %d→%d", a, ids["a"], b, ids["b"])
	}
	quiet(t, tt)
}

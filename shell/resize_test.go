package shell

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// TestFrameResizeHandle drives the splitter the way a pointer and keys do:
// a drag widens, the window's edge caps it, and a double click forgets both.
//
// 1.0 的拖拽是按下即捕获的一次性回调，所以按下、移动、放开要一步步喂给测试器；
// 双击不能用 ClickAt——它永远只报一次点击，得用 ClickCount 才发出 Clicks=2。
func TestFrameResizeHandle(t *testing.T) {
	reported := -1
	f, _ := fixture(SidebarOptions{
		SideWidth: 232, SideMinWidth: 160, SideMaxWidth: 400,
		SideResized: func(width float32) { reported = int(width) },
	})
	tt := uitest.Open(t, f.view, 820, 600)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	pressXY(tt, 232, 300)
	moveXY(tt, 292, 300)
	releaseXY(tt, 292, 300)
	tt.Frame()
	if got := f.SideWidth(); got < 280 || got > 300 {
		t.Fatalf("drag left the width at %v", got)
	}
	if reported < 0 {
		t.Fatal("SideResized never ran")
	}
	// Keys nudge the width, and a drag past the window's edge stops short of it.
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if got := f.SideWidth(); got > 285 {
		t.Fatalf("the left arrow widened the sidebar to %v", got)
	}
	pressXY(tt, f.SideWidth(), 300)
	moveXY(tt, 818, 300)
	releaseXY(tt, 818, 300)
	tt.Frame()
	if got := f.SideWidth(); got > 400 {
		t.Fatalf("the drag passed the maximum: %v", got)
	}
	if got := f.SideWidth(); got != 400 {
		t.Fatalf("the drag did not reach the maximum: %v", got)
	}
	// A double click returns to the width the host asked for at construction.
	edge := f.SideWidth()
	tt.ClickCount(pt(edge, 300), 2)
	tt.Frame()
	if got := f.SideWidth(); got != 232 {
		t.Fatalf("double click left the width at %v", got)
	}
	quiet(t, tt)
}

// TestFrameNarrowWindow keeps the handle reachable inside a small window.
func TestFrameNarrowWindow(t *testing.T) {
	f, _ := fixture(SidebarOptions{SideWidth: 300, SideMinWidth: 160})
	tt := uitest.Open(t, f.view, 340, 600)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	shown := f.sideWidth(340, 1)
	if shown > 337 {
		t.Fatalf("sidebar %v leaves no room for the handle", shown)
	}
	if got := f.SideWidth(); got != 300 {
		t.Fatalf("clipping to the window changed the chosen width to %v", got)
	}
	// 把手仍然够得着：它贴在可见宽度上，而不是被夹掉的那一截上。
	if _, ok := tt.Find("Resize sidebar"); !ok {
		t.Fatalf("a narrow window lost the splitter: %q", tt.Texts())
	}
	// The rail's slice is what a folded sidebar shows, not the opened width.
	f.SetSideExpanded(false)
	tt.Frame()
	tt.Advance(time.Second)
	if got := f.sideWidth(340, 0); got != 0 {
		t.Fatalf("a fold without a rail kept %v of the sidebar", got)
	}
	tt.Frame()
	if _, ok := tt.Find("Resize sidebar"); ok {
		t.Fatal("a folded sidebar kept offering the splitter")
	}
	quiet(t, tt)
}

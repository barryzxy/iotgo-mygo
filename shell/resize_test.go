package shell

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestFrameResizeHandle drives the splitter the way a pointer and keys do:
// a drag widens, the window's edge caps it, and a double click forgets both.
func TestFrameResizeHandle(t *testing.T) {
	reported := -1
	f, _ := fixture(SidebarOptions{
		SideWidth: 232, SideMinWidth: 160, SideMaxWidth: 400,
		SideResized: func(width float32) { reported = int(width) },
	})
	tt := ui.NewTester(f.view, 820, 600)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Press(232, 300)
	tt.Move(292, 300)
	tt.Release(292, 300)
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
	tt.Press(f.SideWidth(), 300)
	tt.Move(818, 300)
	tt.Release(818, 300)
	tt.Frame()
	if got := f.SideWidth(); got > 400 {
		t.Fatalf("the drag passed the maximum: %v", got)
	}
	// A double click returns to the width the host asked for at construction.
	edge := f.SideWidth()
	tt.ClickAt(edge, 300)
	tt.ClickAt(edge, 300)
	tt.Frame()
	if got := f.SideWidth(); got != 232 {
		t.Fatalf("double click left the width at %v", got)
	}
}

// TestFrameNarrowWindow keeps the handle reachable inside a small window.
func TestFrameNarrowWindow(t *testing.T) {
	f, _ := fixture(SidebarOptions{SideWidth: 300, SideMinWidth: 160})
	tt := ui.NewTester(f.view, 340, 600)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	shown := f.sideWidth(340, 1)
	if shown > 337 {
		t.Fatalf("sidebar %v leaves no room for the handle", shown)
	}
	if got := f.SideWidth(); got != 300 {
		t.Fatalf("clipping to the window changed the chosen width to %v", got)
	}
	// The rail's slice is what a folded sidebar shows, not the opened width.
	f.SetSideExpanded(false)
	tt.Frame()
	tt.Advance(time.Second)
	if got := f.sideWidth(340, 0); got != 0 {
		t.Fatalf("a fold without a rail kept %v of the sidebar", got)
	}
}

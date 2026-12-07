package flow

import (
	"os"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// The overview shrinks a screen into a box, so its scale is the tighter of
// the two ways it can fail to fit: width binds a wide board, height a
// tall one. A board with no size has nothing to draw.
func TestMinimapScale(t *testing.T) {
	wide := &Doc{Width: 880, Height: 300}
	if got, want := minimapScale(wide, minimapWide, minimapTall), float32(minimapWide)/880; got != want {
		t.Errorf("a wide screen scaled to %v, want its width to be the bound at %v", got, want)
	}
	tall := &Doc{Width: 200, Height: 900}
	if got, want := minimapScale(tall, minimapWide, minimapTall), float32(minimapTall)/900; got != want {
		t.Errorf("a tall screen scaled to %v, want its height to be the bound at %v", got, want)
	}
	if got := minimapScale(&Doc{}, minimapWide, minimapTall); got != 0 {
		t.Errorf("a screen of no size scaled to %v, want nothing drawn", got)
	}
}

// The box drawn on it is the part of the screen the canvas holds: read
// off the scroll and the room it has, and kept on the board rather than
// hanging over an edge it cannot be scrolled past.
func TestWindowBoxStaysOnTheScreen(t *testing.T) {
	board := &Doc{Width: 800, Height: 400}
	avail := ui.Rect{W: 200, H: 100}
	// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
	if got := windowBox(board, ui.ScrollState{X: 100, Y: 50}, avail, 1); got != (Box{X: 100, Y: 50, W: 200, H: 100}) {
		t.Errorf("a hundred down and right came back %v", got)
	}
	// Zoomed in, the same room holds less of the screen, and the numbers it
	// is scrolled by are content DIPs rather than the screen's own units.
	if got := windowBox(board, ui.ScrollState{X: 200}, avail, 2); got != (Box{X: 100, W: 100, H: 50}) {
		t.Errorf("zoomed to two came back %v", got)
	}
	if got := windowBox(board, ui.ScrollState{X: 5000, Y: 5000}, avail, 1); got != (Box{X: 600, Y: 300, W: 200, H: 100}) {
		t.Errorf("scrolled past the far corner came back %v, want it held there", got)
	}
}

// A screen asked for an overview draws one a person can reach: a press near
// its far end takes the canvas to that corner of the board, which is the
// whole point of the thing.
func TestMinimapPressScrolls(t *testing.T) {
	var view View
	view.Zoom = 2
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{
			Doc:     boardDoc(),
			View:    &view,
			Options: ViewOptions{EnableMinimap: true},
		})
	}, 400, 200)
	tt.Frame()
	r, ok := tt.Find("Overview")
	if !ok {
		t.Fatal("a screen asked for an overview drew none")
	}
	tt.ClickAt(r.X+r.W-4, r.Y+r.H/2)
	tt.Frame()
	if view.Scroll.X <= 0 {
		t.Errorf("a press at the map's far end left the canvas scrolled to %v", view.Scroll.X)
	}
}

// A drag held on the map takes the canvas along with the pointer, and a
// pointer that only passes over it leaves the canvas where it was.
func TestMinimapDragScrolls(t *testing.T) {
	var view View
	view.Zoom = 2
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{
			Doc:     boardDoc(),
			View:    &view,
			Options: ViewOptions{EnableMinimap: true},
		})
	}, 400, 200)
	tt.Frame()
	r, ok := tt.Find("Overview")
	if !ok {
		t.Fatal("a screen asked for an overview drew none")
	}
	tt.Press(r.X+4, r.Y+r.H/2)
	tt.Frame()
	tt.Move(r.X+r.W-4, r.Y+r.H/2)
	tt.Frame()
	if view.Scroll.X <= 0 {
		t.Fatalf("a drag across the map left the canvas at %v", view.Scroll.X)
	}
	tt.Release(r.X+r.W-4, r.Y+r.H/2)
	tt.Frame()
	held := view.Scroll.X
	tt.Move(r.X+4, r.Y+r.H/2)
	tt.Frame()
	if view.Scroll.X != held {
		t.Errorf("passing over the map moved the canvas from %v to %v", held, view.Scroll.X)
	}
}

// Grabbing the overview moves the whole canvas, so it is heard once on the
// grab: the steps of the drag and letting go add no further clicks.
func TestMinimapGrabSoundsOnce(t *testing.T) {
	var view View
	view.Zoom = 2
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{
			Doc:     boardDoc(),
			View:    &view,
			Options: ViewOptions{EnableMinimap: true},
		})
	}, 400, 200)
	tt.Frame()
	r, ok := tt.Find("Overview")
	if !ok {
		t.Fatal("a screen asked for an overview drew none")
	}
	before := baseline()
	tt.Press(r.X+4, r.Y+r.H/2)
	tt.Frame()
	tt.Move(r.X+r.W-4, r.Y+r.H/2)
	tt.Frame()
	tt.Release(r.X+r.W-4, r.Y+r.H/2)
	tt.Frame()
	cues(t, before, sound.Swipe)
}

// A screen nobody asked for one keeps its corner to itself: a wall board
// shows the whole of itself already, and has no place for a map of it.
func TestMinimapNeedsTheAsk(t *testing.T) {
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{Doc: boardDoc(), Options: ViewOptions{EnableZoom: true}})
	}, 400, 200)
	tt.Frame()
	if _, ok := tt.Find("Overview"); ok {
		t.Error("a screen that was not asked for one grew an overview")
	}
}

// An overview and a socket at a pipe's end add no motion: both are drawn
// from where the canvas stands, so a board carrying nothing still asks for
// no frames of its own.
func TestMinimapAsksNoFrames(t *testing.T) {
	var view View
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{
			Doc:     screenOf(FlowNone),
			View:    &view,
			Options: ViewOptions{EnableMinimap: true, ShowPorts: true},
		})
	}, 400, 200)
	if n := framesAt(tt); n > 3 {
		t.Errorf("a still screen with an overview asked for %d frames", n)
	}
}

// A picture of a board being looked over: the overview in its corner and the
// sockets where the pipes end, for a person to look at rather than assert.
func TestMinimapPicture(t *testing.T) {
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	var view View
	view.Zoom = 1.5
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{
			Doc:    screenOf(FlowForward),
			View:   &view,
			Values: Snapshot{"link.main": {State: StateOn, Valid: true}},
			Options: ViewOptions{
				EnableZoom: true, EnablePan: true, ShowFitButton: true,
				EnableMinimap: true, ShowPorts: true,
			},
		})
	}, 900, 500)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	saveShot(t, dir, "flow-overview.png", tt.Image())
}

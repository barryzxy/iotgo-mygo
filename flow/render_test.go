package flow

import (
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The pointer reaches a node only where its outline is painted, so a
// triangle's empty corner is the canvas's rather than the triangle's.
func TestDiagramHitsOnlyTheShape(t *testing.T) {
	doc := New("Test", 400, 200).
		Node("buf", ShapeTriangle).At(10, 10, 180, 180).Title("Buffer").
		Node("adc", ShapeRect).At(220, 10, 160, 180).Title("Convert").
		MustDoc()
	var view View
	var clicked []string
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{
			Doc:         doc,
			View:        &view,
			OnNodeClick: func(n NodeRef) { clicked = append(clicked, n.ID) },
		})
	}, 400, 200)
	tt.Frame()

	clickXY(tt, 100, 100) // the triangle's middle
	tt.Frame()
	clickXY(tt, 185, 15) // its box's corner, which it does not paint
	tt.Frame()
	clickXY(tt, 300, 100) // the rectangle
	tt.Frame()
	if len(clicked) != 2 || clicked[0] != "buf" || clicked[1] != "adc" {
		t.Errorf("the clicks went to %v", clicked)
	}
	if view.Selected != "adc" {
		t.Errorf("the view remembers %q, not the last node chosen", view.Selected)
	}
	quiet(t, tt)
}

// A node's state reaches what assistive technology reads of it, so an alarm
// is not only a color an operator has to notice.
func TestDiagramStateReachesTheNode(t *testing.T) {
	doc := New("Test", 200, 100).
		Node("amp", ShapeRect).At(10, 10, 100, 80).Title("Driver").Status("amp.state").
		MustDoc()
	state := StateOn
	var view View
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{Doc: doc, View: &view, Resolver: func(tag string) (Value, bool) {
			return Value{State: state, Valid: true}, true
		}})
	}, 200, 100)
	tt.Frame()
	running, ok := tt.AccessNamed("Driver")
	if !ok || running.Description == "" {
		t.Fatalf("the node says nothing about itself: %+v %v", running, ok)
	}
	// A value the app holds rather than a signal it was given reaches the
	// screen when the app says it moved, as 1.0 builds a view once.
	state = StateAlarm
	view.Refresh()
	tt.Frame()
	alarm, _ := tt.AccessNamed("Driver")
	if alarm.Description == running.Description {
		t.Errorf("an alarm reads %q, as running does", alarm.Description)
	}
	quiet(t, tt)
}

// The buttons an operator is given really change the zoom, from a screen
// that was fitted to the window rather than one it was written at.
func TestDiagramZoomButtons(t *testing.T) {
	doc := New("Test", 800, 400).
		Node("amp", ShapeRect).At(10, 10, 100, 80).Title("Driver").
		MustDoc()
	var view View
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{
			Doc:     doc,
			View:    &view,
			Options: ViewOptions{EnableZoom: true, ShowFitButton: true},
		})
	}, 400, 200)
	tt.Frame()
	if got := view.Zoom; got != 0 {
		t.Fatalf("a screen the operator has not touched is zoomed to %v", got)
	}
	fit := view.at // the whole screen, drawn as large as the window holds
	if err := tt.Click("Zoom in"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if view.Zoom <= fit {
		t.Errorf("zooming in from a fit of %v left it at %v", fit, view.Zoom)
	}
	if err := tt.Click("Fit"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if view.Zoom != 0 {
		t.Errorf("Fit left the zoom at %v", view.Zoom)
	}
	quiet(t, tt)
}

// A size the operator asks for is come to rather than jumped to, so the
// screen does not lose what they were looking at in a single frame.
func TestDiagramZoomEases(t *testing.T) {
	doc := New("Test", 800, 400).
		Node("amp", ShapeRect).At(10, 10, 100, 80).Title("Driver").
		MustDoc()
	var view View
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{Doc: doc, View: &view, Options: ViewOptions{EnableZoom: true}})
	}, 400, 200)
	tt.Frame()
	from := view.at
	if err := tt.Click("Zoom in"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(zoomEase / 2)
	tt.Frame()
	mid := view.at
	tt.Advance(zoomEase)
	tt.Frame()
	to := view.at
	if !(mid > from && mid < to) {
		t.Errorf("the zoom went %v, %v, %v: no move between the sizes", from, mid, to)
	}
	if math.Abs(float64(to-view.Zoom)) > 1e-3 {
		t.Errorf("the move ended at %v, which is not the %v asked for", to, view.Zoom)
	}
	quiet(t, tt)
}

// The lamp on the screen is the color
// of what the tag reports, so an alarm
// is something an operator sees rather than only something a screen reader
// is told.
func TestDiagramLampShowsTheState(t *testing.T) {
	doc := New("Test", 200, 100).
		Node("amp", ShapeRect).At(10, 10, 100, 80).Title("Driver").Status("amp.state").
		MustDoc()
	state := StateOn
	var pal Palette
	var view View
	tt := ui.NewTester(func() {
		c := ui.Current()
		pal = DefaultPalette(ui.Untrack(c.Theme))
		Diagram(DiagramProps{Doc: doc, View: &view, Resolver: func(tag string) (Value, bool) {
			return Value{State: state, Valid: true}, true
		}})
	}, 200, 100)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	on, alarm := pal.StateColor(StateOn), pal.StateColor(StateAlarm)
	// The middle of the lamp a rect keeps at its top right corner. Which
	// of the two colors it is nearer is asked rather than which it is, so
	// the breathing of an alarm and the edge of a lamp do not decide it.
	if !looksLike(tt.Image(), 96, 24, on, alarm) {
		t.Error("the lamp is not the color of the state the tag reports")
	}
	state = StateAlarm
	view.Refresh()
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if looksLike(tt.Image(), 96, 24, on, alarm) {
		t.Error("an alarm left the lamp the color of a running stage")
	}
	quiet(t, tt)
}

// looksLike says whether a pixel is nearer one color than another, in the
// plain distance between their channels: enough to tell a green lamp from a
// red one while it is half faded for a pulse.
func looksLike(img *image.RGBA, x, y int, a, b s.Color) bool {
	p := img.RGBAAt(x, y)
	d := func(c s.Color) int {
		dr, dg, db := int(p.R)-int(c.R), int(p.G)-int(c.G), int(p.B)-int(c.B)
		return dr*dr + dg*dg + db*db
	}
	return d(a) < d(b)
}

// A node the pointer comes onto, and leaves, is told to the app once each,
// rather than every frame it rests there.
func TestDiagramHoverIsToldOnce(t *testing.T) {
	doc := New("Test", 400, 200).
		Node("buf", ShapeRect).At(10, 10, 180, 180).Title("Buffer").
		MustDoc()
	var view View
	var seen []string
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{
			Doc:         doc,
			View:        &view,
			OnNodeHover: func(n NodeRef, on bool) { seen = append(seen, n.ID+":"+yes(on)) },
		})
	}, 400, 200)
	tt.Frame()
	moveXY(tt, 100, 100)
	tt.Frame()
	tt.Frame()
	moveXY(tt, 300, 100)
	tt.Frame()
	tt.Frame()
	if want := []string{"buf:true", "buf:false"}; len(seen) != 2 || seen[0] != want[0] || seen[1] != want[1] {
		t.Errorf("hover said %q, wanting %q", seen, want)
	}
	if view.Hovered != "" {
		t.Errorf("the pointer left and the view still holds %q", view.Hovered)
	}
	quiet(t, tt)
}

func yes(on bool) string {
	if on {
		return "true"
	}
	return "false"
}

// A value an operator forced is said out loud rather than only drawn with a
// hatch, so what assistive technology reads of a node changes with its
// quality and not only with its state.
func TestDiagramQualityReachesTheNode(t *testing.T) {
	doc := New("Test", 200, 100).
		Node("amp", ShapeRect).At(10, 10, 100, 80).Title("Driver").Status("amp.state").
		MustDoc()
	quality := QualityGood
	var view View
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{Doc: doc, View: &view, Resolver: func(tag string) (Value, bool) {
			return Value{State: StateOn, Number: 3, Valid: true, Quality: quality}, true
		}})
	}, 200, 100)
	tt.Frame()
	measured, ok := tt.AccessNamed("Driver")
	if !ok || measured.Description == "" {
		t.Fatalf("the node says nothing about itself: %+v %v", measured, ok)
	}
	quality = QualityForced
	view.Refresh()
	tt.Frame()
	forced, _ := tt.AccessNamed("Driver")
	if forced.Description == measured.Description {
		t.Errorf("a forced value reads %q, as a measured one does", forced.Description)
	}
	quiet(t, tt)
}

// Dragging an empty part of the canvas moves the screen: what the operator
// pans to is what the scroll container is left showing.
func TestDiagramDragPansTheCanvas(t *testing.T) {
	doc := New("Test", 800, 400).
		Node("amp", ShapeRect).At(10, 10, 100, 80).Title("Driver").
		MustDoc()
	var view View
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{Doc: doc, View: &view, Options: ViewOptions{EnablePan: true}})
	}, 400, 200)
	tt.Frame()
	// Zoomed in so there is somewhere to pan to: a fitted screen has no
	// part of itself off the window.
	view.SetZoom(2)
	tt.Frame()

	pressXY(tt, 300, 150)
	moveXY(tt, 240, 150)
	tt.Frame()
	releaseXY(tt, 240, 150)
	tt.Frame()
	if got := view.Scroll.X(); got < 59 || got > 61 {
		t.Fatalf("a drag of 60 DIP left the canvas scrolled to %v", got)
	}
	quiet(t, tt)
}

// painted counts the pixels of one color in a box of the picture, which is
// how a line drawn in the wrong place is caught without a person looking.
func painted(img *image.RGBA, x, y, w, h int, c s.Color) int {
	n := 0
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			if p := img.RGBAAt(px, py); p.A == 255 && p.R == c.R && p.G == c.G && p.B == c.B {
				n++
			}
		}
	}
	return n
}

// Every state has a color of its own and
// a screen says its own canvas, so a
// lamp really can be read as the state it is and a control room's blue
// board as that blue.
func TestPaletteSaysItsStatesAndItsBoard(t *testing.T) {
	var pal Palette
	tt := ui.NewTester(func() { c := ui.Current(); pal = DefaultPalette(ui.Untrack(c.Theme)) }, 200, 100)
	tt.Frame()

	seen := map[s.Color]State{}
	for _, st := range []State{StateUnknown, StateOff, StateOn, StateWarn, StateAlarm, StateFault} {
		c := pal.StateColor(st)
		if prev, ok := seen[c]; ok {
			t.Fatalf("states %v and %v share a color", prev, st)
		}
		seen[c] = st
	}
	if pal.StateColor(StateAlarm) != pal.PipeAlarm {
		t.Error("an alarm pipe is not colored with the alarm")
	}
	want := s.Hex("#0b2233")
	got := pal.Background(&Doc{Background: "#0b2233"})
	if got != want {
		t.Errorf("the screen's board came back %v, want %v", got, want)
	}
	quiet(t, tt)
}

// A picture of a whole screen, for a person to look at: MM_FRAMES names
// the directory to write it into, and nothing of the pixels is asserted.
func TestDiagramPicture(t *testing.T) {
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip("set MM_FRAMES to write a flow picture")
	}
	doc := New("Transmitter", 800, 400).Background("#0b2233").
		Node("osc", ShapeRectRound).At(20, 40, 160, 120).Title("Oscillator").
		Dot("Power", "osc.p15").Dot("Ready", "osc.ready").
		Node("buf", ShapeTriangle).At(220, 30, 200, 140).Title("Buffer").Status("buf.state").
		Node("drv", ShapeTriangle).At(460, 40, 160, 120).Title("Driver").
		Node("final", ShapeTrapezoid).At(650, 50, 130, 100).Title("Final").
		Node("ad", ShapeRectRound).At(220, 220, 200, 150).Title("A/D Convert").
		Value("Supply", "ad.p15", "%.1f", "V").Value("Bias", "ad.m15", "%.1f", "V").
		Dot("Fault", "ad.err").
		Node("lock", ShapeGroup).At(450, 210, 250, 170).Title("Interlock").Rows(RowBracket).
		Dot("External", "lock.ext").Dot("Wind", "lock.wind").Dot("Door", "lock.door").
		Node("ant", ShapePath).Symbol("M12 2 L12 22 M3 9 L21 9 L12 2 L3 9 M7 22 L17 22", Box{W: 24, H: 24}).
		At(716, 225, 70, 130).Title("Antenna").
		Link("osc", SideRight, "buf", SideLeft).Flow(FlowForward).Tag("link.main").
		Link("buf", SideRight, "drv", SideLeft).Flow(FlowForward).Tag("buf.state").
		Link("drv", SideRight, "final", SideLeft).Flow(FlowBackward).
		Link("ad", SideRight, "lock", SideLeft).
		Link("lock", SideTop, "drv", SideBottom).Flow(FlowPulse).Tag("lock.ok").
		Lead(Port{Node: "ant", Side: SideBottom}, PointAt(751, 390)).
		MustDoc()
	snap := Snapshot{
		"osc.p15":   {State: StateOn, Valid: true},
		"osc.ready": {State: StateOff, Valid: true},
		"buf.state": {State: StateAlarm, Valid: true},
		"ad.p15":    {Number: 15.2, Valid: true},
		"ad.m15":    {Number: -14.8, Valid: true},
		"ad.err":    {State: StateFault, Valid: true},
		"lock.ext":  {State: StateOn, Valid: true},
		"lock.wind": {State: StateWarn, Valid: true},
		"lock.door": {State: StateOn, Valid: true},
		"lock.ok":   {State: StateOn, Valid: true},
		"link.main": {State: StateOn, Valid: true},
	}
	var view View
	tt := ui.NewTester(func() {
		c := ui.Current()
		pal := DefaultPalette(ui.Untrack(c.Theme))
		pal.Grid = s.Hex("#17364a")
		Diagram(DiagramProps{
			Doc:     doc,
			View:    &view,
			Values:  snap,
			Palette: &pal,
			Options: ViewOptions{EnableZoom: true, EnablePan: true, ShowFitButton: true},
		})
	}, 900, 500)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	saveShot(t, dir, "flow-fit.png", tt.Image())
	view.SetZoom(1.6)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	saveShot(t, dir, "flow-zoom.png", tt.Image())
	quiet(t, tt)
}

func saveShot(t *testing.T, dir, name string, img image.Image) {
	t.Helper()
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

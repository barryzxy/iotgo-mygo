package flow

import (
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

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
	tt := ui.NewTester(func(c *ui.Context) {
		Diagram(c, DiagramProps{
			Doc:         doc,
			View:        &view,
			OnNodeClick: func(n NodeRef) { clicked = append(clicked, n.ID) },
		})
	}, 400, 200)
	tt.Frame()

	tt.ClickAt(100, 100) // the triangle's middle
	tt.Frame()
	tt.ClickAt(185, 15) // its box's corner, which it does not paint
	tt.Frame()
	tt.ClickAt(300, 100) // the rectangle
	tt.Frame()
	if len(clicked) != 2 || clicked[0] != "buf" || clicked[1] != "adc" {
		t.Errorf("the clicks went to %v", clicked)
	}
	if view.Selected != "adc" {
		t.Errorf("the view remembers %q, not the last node chosen", view.Selected)
	}
}

// A node's state reaches what assistive technology reads of it, so an alarm
// is not only a color an operator has to notice.
func TestDiagramStateReachesTheNode(t *testing.T) {
	doc := New("Test", 200, 100).
		Node("amp", ShapeRect).At(10, 10, 100, 80).Title("Driver").Status("amp.state").
		MustDoc()
	state := StateOn
	tt := ui.NewTester(func(c *ui.Context) {
		Diagram(c, DiagramProps{Doc: doc, Resolver: func(tag string) (Value, bool) {
			return Value{State: state, Valid: true}, true
		}})
	}, 200, 100)
	tt.Frame()
	running, ok := tt.Access("Driver")
	if !ok || running.Description == "" {
		t.Fatalf("the node says nothing about itself: %+v %v", running, ok)
	}
	state = StateAlarm
	tt.Frame()
	alarm, _ := tt.Access("Driver")
	if alarm.Description == running.Description {
		t.Errorf("an alarm reads %q, as running does", alarm.Description)
	}
}

// The buttons an operator is given really change the zoom, from a screen
// that was fitted to the window rather than one it was written at.
func TestDiagramZoomButtons(t *testing.T) {
	doc := New("Test", 800, 400).
		Node("amp", ShapeRect).At(10, 10, 100, 80).Title("Driver").
		MustDoc()
	var view View
	tt := ui.NewTester(func(c *ui.Context) {
		Diagram(c, DiagramProps{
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
}

// A size the operator asks for is come to rather than jumped to, so the
// screen does not lose what they were looking at in a single frame.
func TestDiagramZoomEases(t *testing.T) {
	doc := New("Test", 800, 400).
		Node("amp", ShapeRect).At(10, 10, 100, 80).Title("Driver").
		MustDoc()
	var view View
	tt := ui.NewTester(func(c *ui.Context) {
		Diagram(c, DiagramProps{Doc: doc, View: &view, Options: ViewOptions{EnableZoom: true}})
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
	tt := ui.NewTester(func(c *ui.Context) {
		pal = DefaultPalette(c.Theme())
		Diagram(c, DiagramProps{Doc: doc, Resolver: func(tag string) (Value, bool) {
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
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if looksLike(tt.Image(), 96, 24, on, alarm) {
		t.Error("an alarm left the lamp the color of a running stage")
	}
}

// looksLike says whether a pixel is nearer one color than another, in the
// plain distance between their channels: enough to tell a green lamp from a
// red one while it is half faded for a pulse.
func looksLike(img *image.RGBA, x, y int, a, b ui.Color) bool {
	p := img.RGBAAt(x, y)
	d := func(c ui.Color) int {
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
	tt := ui.NewTester(func(c *ui.Context) {
		Diagram(c, DiagramProps{
			Doc:         doc,
			View:        &view,
			OnNodeHover: func(n NodeRef, on bool) { seen = append(seen, n.ID+":"+yes(on)) },
		})
	}, 400, 200)
	tt.Frame()
	tt.Move(100, 100)
	tt.Frame()
	tt.Frame()
	tt.Move(300, 100)
	tt.Frame()
	tt.Frame()
	if want := []string{"buf:true", "buf:false"}; len(seen) != 2 || seen[0] != want[0] || seen[1] != want[1] {
		t.Errorf("hover said %q, wanting %q", seen, want)
	}
	if view.Hovered != "" {
		t.Errorf("the pointer left and the view still holds %q", view.Hovered)
	}
}

func yes(on bool) string {
	if on {
		return "true"
	}
	return "false"
}

// A node's own lamp sits on the shape it belongs to, rather than in the
// corner of the box a triangle, an up triangle or a rhombus leaves empty.
func TestOwnDotSitsOnItsShape(t *testing.T) {
	r := ui.Rect{W: 200, H: 100}
	for _, shape := range []ShapeKind{ShapeRect, ShapeRectRound, ShapeTriangle, ShapeTriangleUp, ShapeTrapezoid, ShapeDiamond, ShapeCircle} {
		n := &Node{ID: "n", Shape: shape}
		x, y := markAt(n, r, 8, 12, 6)
		if !shapeFor(n, r, 8).contains(x, y) {
			t.Errorf("%d: the lamp at %v, %v is off the shape", shape, x, y)
		}
	}
}

// A quality badge is larger than a lamp and
// goes to a corner of its own, so
// it too has to land on the shape and
// not on top of the lamp it shares the
// node with.
func TestQualityBadgeSitsBesideTheLamp(t *testing.T) {
	r := ui.Rect{W: 200, H: 100}
	for _, shape := range []ShapeKind{ShapeRect, ShapeRectRound, ShapeTriangle, ShapeTriangleUp, ShapeTrapezoid, ShapeDiamond, ShapeCircle, ShapePath} {
		n := &Node{ID: "n", Shape: shape, SVG: "M 0 0 L 24 24", SVGBox: Box{W: 24, H: 24}}
		lx, ly := markAt(n, r, 8, 12, 6)
		bx, by := markAt(n, r, 8, 20, 6, Point{X: lx, Y: ly})
		if shape != ShapePath && !shapeFor(n, r, 8).contains(bx, by) {
			t.Errorf("%d: the badge at %v, %v is off the shape", shape, bx, by)
		}
		if bx < lx+12 && bx+20 > lx && by < ly+12 && by+20 > ly {
			t.Errorf("%d: the badge at %v,%v covers the lamp at %v,%v", shape, bx, by, lx, ly)
		}
	}
}

// A value an operator forced is said out loud rather than only drawn with a
// hatch, so what assistive technology reads of a node changes with its
// quality and not only with its state.
func TestDiagramQualityReachesTheNode(t *testing.T) {
	doc := New("Test", 200, 100).
		Node("amp", ShapeRect).At(10, 10, 100, 80).Title("Driver").Status("amp.state").
		MustDoc()
	quality := QualityGood
	tt := ui.NewTester(func(c *ui.Context) {
		Diagram(c, DiagramProps{Doc: doc, Resolver: func(tag string) (Value, bool) {
			return Value{State: StateOn, Number: 3, Valid: true, Quality: quality}, true
		}})
	}, 200, 100)
	tt.Frame()
	measured, ok := tt.Access("Driver")
	if !ok || measured.Description == "" {
		t.Fatalf("the node says nothing about itself: %+v %v", measured, ok)
	}
	quality = QualityForced
	tt.Frame()
	forced, _ := tt.Access("Driver")
	if forced.Description == measured.Description {
		t.Errorf("a forced value reads %q, as a measured one does", forced.Description)
	}
}

// Six rows of a node wider than they are
// tall used to be laid in one line
// across it, and their text ran over whatever stood next to the node. The
// grid now takes the columns its width holds.
func TestGridColumnsSpreadRowsOverTheirNode(t *testing.T) {
	widths := []float32{64, 60, 62, 70, 66, 68}
	if got := gridColumns(widths, 246, 8); got != 3 {
		t.Errorf("rows up to 70 across a node 246 wide took %d columns, wanting 3", got)
	}
	// Never more columns than there are rows to fill them.
	if got := gridColumns(widths, 1000, 8); got != len(widths) {
		t.Errorf("six rows in room for twelve took %d columns", got)
	}
	// A row wider than its node on its
	// own still gets a column, so none of
	// them is dropped from the screen.
	if got := gridColumns([]float32{400, 380}, 100, 8); got != 1 {
		t.Errorf("two rows too wide for their node took %d columns, wanting 1", got)
	}
}

// Dragging an empty part of the canvas moves the screen: what the operator
// pans to is what the scroll container is left showing.
func TestDiagramDragPansTheCanvas(t *testing.T) {
	doc := New("Test", 800, 400).
		Node("amp", ShapeRect).At(10, 10, 100, 80).Title("Driver").
		MustDoc()
	var view View
	tt := ui.NewTester(func(c *ui.Context) {
		Diagram(c, DiagramProps{Doc: doc, View: &view, Options: ViewOptions{EnablePan: true}})
	}, 400, 200)
	tt.Frame()
	// Zoomed in so there is somewhere to pan to: a fitted screen has no
	// part of itself off the window.
	view.Zoom = 2
	tt.Frame()

	tt.Press(300, 150)
	tt.Move(240, 150)
	tt.Frame()
	tt.Release(240, 150)
	tt.Frame()
	if got := view.Scroll.X; got < 59 || got > 61 {
		t.Fatalf("a drag of 60 DIP left the canvas scrolled to %v", got)
	}
}

// The branch line over a bracketed row joins every item of it: a tick down
// the middle, a span across, and one drop to each share of the width.
func TestBracketJoinsTheRowsItIsOver(t *testing.T) {
	segs := bracketSegs(120, 20, 3)
	if len(segs) != 5 {
		t.Fatalf("three items gave %d segments, want a riser, a span and three ticks", len(segs))
	}
	if riser, span := segs[0], segs[1]; riser[0] != 60 || riser[3] != 10 || span[0] != 20 || span[2] != 100 {
		t.Errorf("the riser is %+v and the span %+v", riser, span)
	}
	for i, seg := range segs[2:] {
		if want := 20 + float32(i)*40; seg[0] != want || seg[1] != 10 || seg[3] != 20 {
			t.Errorf("tick %d is %+v, want it down from %v,10", i, seg, want)
		}
	}
	if got := bracketSegs(120, 20, 1); got != nil {
		t.Errorf("one item is given a bracket of %d segments", len(got))
	}
}

// A Draw callback paints in the window's coordinates, so a branch line that
// leaves out the corner of the element it belongs to lands at the top left
// of the screen instead of over the rows it joins.
func TestBracketStaysInsideItsFrame(t *testing.T) {
	doc := New("Test", 600, 300).
		Node("lock", ShapeGroup).At(200, 120, 240, 120).Title("Interlock").Rows(RowBracket).
		Dot("External", "lock.ext").Dot("Wind", "lock.wind").Dot("Door", "lock.door").
		MustDoc()
	var pal Palette
	tt := ui.NewTester(func(c *ui.Context) {
		pal = DefaultPalette(c.Theme())
		Diagram(c, DiagramProps{Doc: doc, Values: Snapshot{
			"lock.ext":  {State: StateOn, Valid: true},
			"lock.wind": {State: StateWarn, Valid: true},
			"lock.door": {State: StateOn, Valid: true},
		}})
	}, 600, 300)
	tt.Frame()
	img := tt.Image()
	// The span runs the width of the frame just under its name, which is
	// hundreds of pixels of the pipe's own color.
	if n := painted(img, 210, 140, 220, 25, pal.Pipe); n < 100 {
		t.Errorf("the branch line gave %d pixels inside its frame", n)
	}
	if n := painted(img, 0, 0, 120, 40, pal.Pipe); n > 0 {
		t.Errorf("%d pixels of it were left at the window's corner", n)
	}
}

// painted counts the pixels of one color in a box of the picture, which is
// how a line drawn in the wrong place is caught without a person looking.
func painted(img *image.RGBA, x, y, w, h int, c ui.Color) int {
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
	tt := ui.NewTester(func(c *ui.Context) { pal = DefaultPalette(c.Theme()) }, 200, 100)
	tt.Frame()

	seen := map[ui.Color]State{}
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
	want := ui.Hex("#0b2233")
	got := pal.Background(&Doc{Background: "#0b2233"})
	if got != want {
		t.Errorf("the screen's board came back %v, want %v", got, want)
	}
}

// A picture of a whole screen, for a person to look at: MM_FRAMES names
// the directory to write it into, and nothing of the pixels is asserted.
func TestDiagramPicture(t *testing.T) {
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip()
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
	tt := ui.NewTester(func(c *ui.Context) {
		pal := DefaultPalette(c.Theme())
		pal.Grid = ui.Hex("#17364a")
		Diagram(c, DiagramProps{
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
	view.Zoom = 1.6
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	saveShot(t, dir, "flow-zoom.png", tt.Image())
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

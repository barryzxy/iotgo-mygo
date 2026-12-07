package flow

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Two pipes that cross are told apart by where the pointer was: the nearer
// leg wins, and a place that is beside none of them is the canvas's own.
func TestLinkHitTakesTheNearerPipe(t *testing.T) {
	links := []drawnLink{
		{pts: []Point{{0, 0}, {100, 0}}, paint: linkPaint{Width: 2}},
		{pts: []Point{{0, 30}, {100, 30}}, paint: linkPaint{Width: 2}},
		{pts: []Point{{60, 6}, {60, 24}}, paint: linkPaint{Width: 2}},
	}
	if got := linkHit(links, 1, 10, 3); got != 0 {
		t.Errorf("under the top pipe, hit %d", got)
	}
	if got := linkHit(links, 1, 10, 27); got != 1 {
		t.Errorf("over the lower pipe, hit %d", got)
	}
	if got := linkHit(links, 1, 63, 15); got != 2 {
		t.Errorf("beside the leg between them, hit %d", got)
	}
	if got := linkHit(links, 1, 20, 15); got != -1 {
		t.Errorf("in the empty middle, hit %d", got)
	}
	// What counts as close enough is the window's, in DIPs: at a fifth of
	// the size the same six DIPs are thirty of the screen's own units.
	alone := []drawnLink{{pts: []Point{{0, 0}, {1000, 0}}, paint: linkPaint{Width: 2}}}
	if got := linkHit(alone, 0.2, 50, 20); got != 0 {
		t.Errorf("zoomed out, the pipe hit %d", got)
	}
	if got := linkHit(alone, 0.2, 50, 100); got != -1 {
		t.Errorf("zoomed out, nowhere near the pipe hit %d", got)
	}
}

// Tab walks the parts of a screen that show, in the order they were
// written, and Enter does what a press of the one it stopped at would do.
func TestDiagramTabsThroughItsNodes(t *testing.T) {
	doc := New("Test", 600, 200).
		Node("buf", ShapeRect).At(10, 10, 180, 180).Title("Buffer").
		Node("gone", ShapeRect).At(210, 10, 100, 80).Title("Off").Hidden(true).
		Node("adc", ShapeRect).At(210, 100, 180, 90).Title("Convert").
		MustDoc()
	var view View
	var clicked []string
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{
			Doc:         doc,
			View:        &view,
			OnNodeClick: func(n NodeRef) { clicked = append(clicked, n.ID) },
		})
	}, 600, 200)
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Buffer") {
		t.Fatal("Tab does not focus the first node")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(clicked) != 1 || clicked[0] != "buf" {
		t.Fatalf("Enter went to %v", clicked)
	}
	if view.Selected != "buf" {
		t.Errorf("Enter left the view choosing %q", view.Selected)
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Off") {
		t.Fatal("Tab walked a node the screen does not show")
	}
	if !tt.Focused("Convert") {
		t.Fatal("Tab does not focus the next node that shows")
	}
	quiet(t, tt)
}

// The keys an operator at the screen reaches for make it larger, smaller and
// fitted again, the same as the buttons do.
func TestDiagramKeyboardZooms(t *testing.T) {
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
	tt.Advance(zoomEase)
	tt.Frame()
	if view.Zoom != 0 {
		t.Fatalf("an untouched screen is zoomed to %v", view.Zoom)
	}
	fit := view.at
	// The focus has to be inside the screen for its keys to answer, which
	// is what keeps a plus typed into a field elsewhere a plus.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Driver") {
		t.Fatal("Tab does not focus the node")
	}
	tt.Key(0, ui.KeyEqual)
	tt.Advance(zoomEase)
	tt.Frame()
	bigger := view.at
	if bigger <= fit {
		t.Fatalf("a plus from a fit of %v left the screen at %v", fit, bigger)
	}
	tt.Key(ui.Shift, ui.KeyEqual)
	tt.Advance(zoomEase)
	tt.Frame()
	if view.at <= bigger {
		t.Errorf("a shifted plus left the screen at %v, from %v", view.at, bigger)
	}
	shifted := view.at
	tt.Key(0, ui.KeyMinus)
	tt.Advance(zoomEase)
	tt.Frame()
	if view.at >= shifted {
		t.Errorf("a minus left the screen at %v, from %v", view.at, shifted)
	}
	tt.Key(0, ui.Key0)
	tt.Advance(zoomEase)
	tt.Frame()
	if view.Zoom != 0 {
		t.Errorf("a nought left the ask at %v", view.Zoom)
	}
	if got := view.at; got < fit-1e-3 || got > fit+1e-3 {
		t.Errorf("a nought left the screen drawn at %v, not at the fit of %v", got, fit)
	}
	quiet(t, tt)
}

// The arrows move a screen that is larger than the window it is shown in,
// which is how an operator pans to the far side of a plant without letting
// go of the keys.
func TestDiagramArrowsPanTheScreen(t *testing.T) {
	doc := New("Test", 1600, 800).
		Node("near", ShapeRect).At(10, 10, 200, 160).Title("Near").
		Node("far", ShapeRect).At(1300, 600, 200, 160).Title("Far").
		MustDoc()
	var view View
	// Zoomed to what the screen was written at, so part of it hangs over the
	// window: a fitted screen has nothing off the edge to pan to.
	view.SetZoom(1)
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{Doc: doc, View: &view, Options: ViewOptions{EnablePan: true}})
	}, 400, 200)
	tt.Frame()
	if x, y := scrolled(&view); x != 0 || y != 0 {
		t.Fatalf("a screen nobody has touched is scrolled to %v, %v", x, y)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if x, y := scrolled(&view); x <= 0 || y <= 0 {
		t.Fatalf("the arrows left the scroll at %v, %v", x, y)
	}
	quiet(t, tt)
}

// A pipe is chosen where it is stroked, which is nowhere near the parts at
// either end of it, so an app can
// be told which line an operator meant. The
// part under a pointer is still the part's own: a pipe that runs beside a
// node does not take the node's click.
func TestDiagramClicksALink(t *testing.T) {
	doc := New("Test", 400, 200).
		Node("a", ShapeRect).At(10, 60, 80, 80).Title("First").
		Node("b", ShapeRect).At(310, 60, 80, 80).Title("Second").
		Link("a", SideRight, "b", SideLeft).
		MustDoc()
	var view View
	var hits []LinkRef
	var clicked []string
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{
			Doc:         doc,
			View:        &view,
			OnNodeClick: func(n NodeRef) { clicked = append(clicked, n.ID) },
			OnLinkClick: func(l LinkRef) { hits = append(hits, l) },
		})
	}, 400, 200)
	tt.Frame()

	clickXY(tt, 200, 100) // the run between the two
	tt.Frame()
	if len(hits) != 1 {
		t.Fatalf("the pipe took %d clicks", len(hits))
	}
	if hits[0].Link.From.Node != "a" || hits[0].Link.To.Node != "b" {
		t.Errorf("the click went to %v to %v", hits[0].Link.From.Node, hits[0].Link.To.Node)
	}
	// Where the operator pointed is said in the screen's own units, which
	// is what an app matches its own points against.
	if hits[0].At.X < 195 || hits[0].At.X > 205 || hits[0].At.Y < 95 || hits[0].At.Y > 105 {
		t.Errorf("the click was reported at %v", hits[0].At)
	}
	// Empty canvas is nothing's, and a node is a node.
	clickXY(tt, 200, 20)
	tt.Frame()
	if len(hits) != 1 {
		t.Fatalf("the empty canvas took %d clicks", len(hits))
	}
	clickXY(tt, 50, 100)
	tt.Frame()
	if len(hits) != 1 {
		t.Fatalf("a node became a pipe: %d clicks", len(hits))
	}
	if len(clicked) != 1 || clicked[0] != "a" {
		t.Errorf("the node beside the pipe went to %v", clicked)
	}
	quiet(t, tt)
}

// A pipe is still the pipe an operator meant when the screen is drawn larger
// than the window and scrolled away from where it began: what they pointed
// at is said back in the screen's own units, not in the window's.
func TestDiagramClicksAPipeOnAScrolledScreen(t *testing.T) {
	doc := New("Test", 800, 400).
		Node("a", ShapeRect).At(100, 300, 120, 100).Title("First").
		Node("b", ShapeRect).At(600, 300, 80, 100).Title("Second").
		Link("a", SideRight, "b", SideLeft).
		MustDoc()
	var view View
	var hits []LinkRef
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{
			Doc:         doc,
			View:        &view,
			Options:     ViewOptions{EnableZoom: true, EnablePan: true},
			OnLinkClick: func(l LinkRef) { hits = append(hits, l) },
		})
	}, 400, 200)
	tt.Frame()
	view.SetZoom(1)
	tt.Advance(zoomEase)
	tt.Frame()
	scrollTheCanvas(tt, &view, 300, 200)
	if view.Scroll.X() <= 0 || view.Scroll.Y() <= 0 {
		t.Fatalf("the screen is not scrolled away: %v, %v", view.Scroll.X(), view.Scroll.Y())
	}

	at := Point{400, 350} // on the run between the two, in the screen's units
	clickXY(tt, at.X*view.at-view.Scroll.X(), at.Y*view.at-view.Scroll.Y())
	tt.Frame()
	if len(hits) != 1 {
		t.Fatalf("the pipe took %d clicks", len(hits))
	}
	if gap := pointDist(hits[0].At, at); gap > 2 {
		t.Errorf("the click was reported at %v, %v away from %v", hits[0].At, gap, at)
	}
	quiet(t, tt)
}

// A drag that ends over the pipes was a
// pan, not a pipe being chosen, so an
// operator who meant to move the screen does not find a line opened.
func TestDiagramDragDoesNotClickALink(t *testing.T) {
	doc := New("Test", 400, 200).
		Node("a", ShapeRect).At(10, 60, 80, 80).Title("First").
		Node("b", ShapeRect).At(310, 60, 80, 80).Title("Second").
		Link("a", SideRight, "b", SideLeft).
		MustDoc()
	var view View
	var hits []LinkRef
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{
			Doc:         doc,
			View:        &view,
			Options:     ViewOptions{EnablePan: true},
			OnLinkClick: func(l LinkRef) { hits = append(hits, l) },
		})
	}, 400, 200)
	tt.Frame()
	pressXY(tt, 200, 100) // the run between the two
	tt.Frame()
	moveXY(tt, 260, 100)
	tt.Frame()
	releaseXY(tt, 260, 100)
	tt.Frame()
	if len(hits) != 0 {
		t.Fatalf("a drag chose %v", hits)
	}
	quiet(t, tt)
}

// A pan ends where the pointer lets go. It
// used to go on with the moves that
// followed, however far they came from the press, because a press the canvas
// was left holding had no release coming to it at all.
func TestDiagramPanEndsWhenThePointerLetsGo(t *testing.T) {
	doc := New("Test", 800, 400).
		Node("amp", ShapeRect).At(10, 10, 100, 80).Title("Driver").
		MustDoc()
	var view View
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{Doc: doc, View: &view, Options: ViewOptions{EnablePan: true}})
	}, 400, 200)
	tt.Frame()
	view.SetZoom(2)
	tt.Advance(zoomEase)
	tt.Frame()

	pressXY(tt, 300, 150)
	moveXY(tt, 240, 150)
	tt.Frame()
	releaseXY(tt, 240, 150)
	tt.Frame()
	dragged := view.Scroll.X()
	if dragged < 59 || dragged > 61 {
		t.Fatalf("a drag of 60 DIP left the canvas scrolled to %v", dragged)
	}
	moveXY(tt, 100, 60) // the pointer goes on its way with nothing held
	tt.Frame()
	if view.Scroll.X() != dragged {
		t.Errorf("a move with no button held scrolled the screen from %v to %v",
			dragged, view.Scroll.X())
	}
	quiet(t, tt)
}

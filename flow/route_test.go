package flow

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func routeDoc(nodes ...Node) *Doc {
	return &Doc{Name: "route test", Width: 1000, Height: 600, Nodes: nodes}
}

var (
	leftNode  = Node{ID: "a", Box: Box{X: 100, Y: 100, W: 60, H: 40}}
	rightNode = Node{ID: "b", Box: Box{X: 400, Y: 300, W: 60, H: 40}}
)

func TestOrthogonalRunTurnsOnTheAxes(t *testing.T) {
	d := routeDoc(leftNode, rightNode)
	pts := route(d, Link{
		From:  Port{Node: "a", Side: SideRight},
		To:    Port{Node: "b", Side: SideLeft},
		Route: RouteOrthogonal,
	}, 16)
	// The stubs fold into the legs they run along, so what is left is the
	// port, one turn out of it, one turn into the other, the other port.
	if want := []Point{{160, 120}, {280, 120}, {280, 320}, {400, 320}}; !sameRoute(pts, want) {
		t.Fatalf("route = %v, want %v", pts, want)
	}
	for i := 1; i < len(pts); i++ {
		if pts[i].X != pts[i-1].X && pts[i].Y != pts[i-1].Y {
			t.Errorf("leg %v..%v is diagonal, want the axes only", pts[i-1], pts[i])
		}
	}
}

// Two ports that neither line up nor are given places to turn at are joined
// by the straight line between them: the route a screen gets by asking for
// none, because a pipe that only goes where
// its two ends are is the one an
// operator can follow with the eye.
func TestDefaultRunJoinsThePortsDirectly(t *testing.T) {
	d := routeDoc(leftNode, rightNode)
	pts := route(d, Link{From: Port{Node: "a", Side: SideRight}, To: Port{Node: "b", Side: SideLeft}}, 16)
	if want := []Point{{160, 120}, {400, 320}}; !sameRoute(pts, want) {
		t.Errorf("route = %v, want %v: the two ports and no turn between them", pts, want)
	}
}

func TestOrthogonalRunTurnsAtAPortHeight(t *testing.T) {
	// A lead out of a's side into b's top goes across and down, and turns
	// at b's height rather than at the stub outside its port.
	d := routeDoc(leftNode, rightNode)
	pts := route(d, Link{
		From:  Port{Node: "a", Side: SideRight},
		To:    Port{Node: "b", Side: SideTop},
		Route: RouteOrthogonal,
	}, 16)
	if len(pts) < 2 || !samePoint(pts[0], Point{160, 120}) || !samePoint(pts[len(pts)-1], Point{430, 300}) {
		t.Fatalf("route = %v, want it between the two ports", pts)
	}
	for i := 1; i < len(pts); i++ {
		if pts[i].X != pts[i-1].X && pts[i].Y != pts[i-1].Y {
			t.Errorf("leg %v..%v is diagonal, want the axes only", pts[i-1], pts[i])
		}
	}
}

func TestAlignedPortsDropTheirStubs(t *testing.T) {
	// Two ports at one height need no turn: the stubs and the middle leg
	// between them are all straight, and a route that kept them would
	// round corners that never bend.
	d := routeDoc(leftNode, Node{ID: "b", Box: Box{X: 400, Y: 100, W: 60, H: 40}})
	pts := route(d, Link{From: Port{Node: "a", Side: SideRight}, To: Port{Node: "b", Side: SideLeft}}, 16)
	if want := []Point{{160, 120}, {400, 120}}; !sameRoute(pts, want) {
		t.Errorf("route = %v, want the two ports alone", pts)
	}
}

func TestViaAndStraightRoutes(t *testing.T) {
	d := routeDoc(leftNode, rightNode)
	via := route(d, Link{
		From: Port{Node: "a", Side: SideBottom},
		To:   Port{Node: "b", Side: SideTop},
		Via:  []Point{{X: 130, Y: 500}, {X: 430, Y: 500}},
	}, 16)
	if want := []Point{{130, 140}, {130, 500}, {430, 500}, {430, 300}}; !sameRoute(via, want) {
		t.Errorf("via route = %v, want the places given and nothing else", via)
	}

	straight := route(d, Link{
		From:  Port{Node: "a", Side: SideRight},
		To:    Port{Node: "b", Side: SideLeft},
		Route: RouteStraight,
	}, 16)
	if want := []Point{{160, 120}, {400, 320}}; !sameRoute(straight, want) {
		t.Errorf("straight route = %v, want the ports joined as the crow flies", straight)
	}
}

// A flow's tail is a piece of the
// pipe it runs along, cut by length rather
// than by point, so it bends where the
// pipe bends and its head is on it.
func TestFlowTailIsCutFromItsPipe(t *testing.T) {
	pts := []Point{{X: 0, Y: 0}, {X: 100, Y: 0}, {X: 100, Y: 50}}
	if got := pathLen(pts); got != 150 {
		t.Fatalf("the route is %v long, wanting 150", got)
	}
	if head := along(pts, 120); !samePoint(head, Point{X: 100, Y: 20}) {
		t.Errorf("120 along the route is at %v, wanting the second leg", head)
	}
	// Neither end of the piece is one of the route's own points, and the
	// turn the piece passes over is kept inside it.
	tail := between(pts, 20, 120)
	want := []Point{{X: 20, Y: 0}, {X: 100, Y: 0}, {X: 100, Y: 20}}
	if !sameRoute(tail, want) {
		t.Errorf("the piece is %v, wanting %v", tail, want)
	}
	// A piece of no length, or one past
	// the end of the pipe, is nothing to
	// paint rather than a line back to the start.
	if got := between(pts, 60, 60); got != nil {
		t.Errorf("a piece of no length is %v, wanting none", got)
	}
	if got := along(pts, 900); !samePoint(got, Point{X: 100, Y: 50}) {
		t.Errorf("past the end of the pipe the head went to %v", got)
	}
}

func TestCanvasPointPortAndDanglingEnd(t *testing.T) {
	// A branch line inside a frame starts at a place, not at a node.
	d := routeDoc(leftNode)
	at := &Point{X: 50, Y: 60}
	pts := route(d, Link{From: Port{At: at}, To: Port{Node: "a", Side: SideLeft}}, 16)
	if !samePoint(pts[0], *at) {
		t.Errorf("route starts at %v, want the place it was given", pts[0])
	}
	if !samePoint(pts[len(pts)-1], Point{100, 120}) {
		t.Errorf("route ends at %v, want a's left port", pts[len(pts)-1])
	}

	// An end at no node of this screen draws nothing rather than guess.
	if got := route(d, Link{From: Port{Node: "a", Side: SideRight}, To: Port{Node: "gone", Side: SideLeft}}, 16); got != nil {
		t.Errorf("route to a missing node = %v, want none", got)
	}
	// Nor does a link whose two ends are the same place.
	if got := route(d, Link{From: Port{At: at}, To: Port{At: at}}, 16); got != nil {
		t.Errorf("route to the same place = %v, want none", got)
	}
}

func TestRoutePathMapsScreenUnitsOntoTheRect(t *testing.T) {
	pts := []Point{{X: 0, Y: 0}, {X: 100, Y: 0}, {X: 100, Y: 50}}
	r := ui.Rect{X: 10, Y: 10}
	path := routePath(pts, r, 2, 8)
	if got, want := path.Bounds(), (ui.Rect{X: 10, Y: 10, W: 200, H: 100}); got != want {
		t.Errorf("bounds = %v, want %v: the points at twice their units", got, want)
	}
	// A corner rounding never reaches past the bend it turns.
	if got := routePath(pts, r, 2, 40).Bounds(); got.W > 200 || got.H > 100 {
		t.Errorf("rounded bounds = %v, want it inside the run's own box", got)
	}
	if dir(pts, true) != (Point{0, 1}) || dir(pts, false) != (Point{1, 0}) {
		t.Errorf("directions = %v and %v, want down into the end and out of the start",
			dir(pts, true), dir(pts, false))
	}
}

func sameRoute(got, want []Point) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if !samePoint(got[i], want[i]) {
			return false
		}
	}
	return true
}

func samePoint(a, b Point) bool {
	return abs(a.X-b.X) < 0.01 && abs(a.Y-b.Y) < 0.01
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

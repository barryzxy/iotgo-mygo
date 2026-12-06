package flow

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

var shapeRect = ui.Rect{X: 10, Y: 20, W: 200, H: 100}

func TestShapeHitsOnlyWhereItPaints(t *testing.T) {
	tri := pathFor(ShapeTriangle, shapeRect, 0)
	// The point of a right-pointing triangle is its corner, and the box
	// drawn around it is not the shape.
	if !tri.Contains(10, 70) || !tri.Contains(110, 70) {
		t.Error("triangle misses its back and middle")
	}
	if tri.Contains(210, 21) {
		t.Error("triangle hits the corner of its box, which it does not paint")
	}
	if tri.Contains(60, 25) || !tri.Contains(60, 40) {
		t.Error("triangle paints outside its upper edge, or not inside it")
	}

	trap := pathFor(ShapeTrapezoid, shapeRect, 0)
	if trap.Contains(210, 21) || trap.Contains(210, 119) {
		t.Error("trapezoid hits its narrow side where it has pulled in")
	}
	if !trap.Contains(209, 70) {
		t.Error("trapezoid misses the middle of its narrow side")
	}

	diamond := pathFor(ShapeDiamond, shapeRect, 0)
	if diamond.Contains(11, 21) || !diamond.Contains(110, 70) {
		t.Error("diamond fills its box's corner")
	}

	ell := pathFor(ShapeCircle, shapeRect, 0)
	if ell.Contains(11, 21) || !ell.Contains(110, 21) {
		t.Error("ellipse fills its box's corner, or misses its edge")
	}
}

func TestRoundedCornersAndGroupFrame(t *testing.T) {
	// A rounded corner keeps the point of its box bare; the same shape
	// with no radius paints it.
	square := pathFor(ShapeRectRound, shapeRect, 0)
	if !square.Contains(10.5, 20.5) {
		t.Error("a rounded shape with no radius is not a rectangle")
	}
	round := pathFor(ShapeRectRound, shapeRect, 12)
	if round.Contains(10.5, 20.5) {
		t.Error("a rounded corner reaches into the point of its box")
	}
	if !round.Contains(30, 40) {
		t.Error("a rounded corner cuts the face away")
	}
	// Radius past half the shorter side clamps rather than folding over.
	group := pathFor(ShapeGroup, shapeRect, 500)
	if !group.Contains(110, 70) || !group.Contains(110, 20.5) {
		t.Error("a clamped group frame does not fill its box")
	}
}

func TestSymbolMapsOntoItsBox(t *testing.T) {
	// A 24-unit icon drawn into a taller box keeps its proportions and
	// sits centered, so its top and bottom bands are not its own.
	n := &Node{
		ID:     "ant",
		Shape:  ShapePath,
		SVG:    "M0 0 H24 V24 H0 Z",
		SVGBox: Box{W: 24, H: 24},
		Box:    Box{X: 100, Y: 0, W: 40, H: 80},
	}
	sh := shapeFor(n, ui.Rect{X: 100, Y: 0, W: 40, H: 80}, 0)
	if sh.path == nil {
		t.Fatal("a symbol's path data did not make an outline")
	}
	// k = 40/24, so the symbol paints y
	// 20..60 of the box and none of it
	// above or below.
	if !sh.contains(120, 40) {
		t.Error("symbol misses its own center")
	}
	if sh.contains(120, 10) || sh.contains(120, 70) {
		t.Error("symbol answers for the space left around it")
	}

	// Data that will not parse must still leave something to click.
	bad := &Node{ID: "x", Shape: ShapePath, SVG: "M 0 0 Q", SVGBox: Box{W: 24, H: 24}, Box: n.Box}
	if got := shapeFor(bad, ui.Rect{X: 100, Y: 0, W: 40, H: 80}, 0); !got.contains(120, 40) {
		t.Error("unparseable path data paints nothing where a box should show")
	}
}

func TestSymbolLampSitsOnItsArt(t *testing.T) {
	// A lamp set on a symbol belongs to the line it lights, not to the
	// empty corner of the box the art is drawn inside.
	sym, err := parseSymbol("M12 2 L12 22 M3 9 L21 9 L12 2 L3 9 M7 22 L17 22")
	if err != nil {
		t.Fatal(err)
	}
	// The 24 units of the data twice over,
	// so a point of it is twice as
	// far in from the corner it is drawn at.
	f := fitSymbol(Box{W: 24, H: 24}, sym.Box(), ui.Rect{W: 48, H: 48})

	// Aimed beside the mast, the lamp comes back to the mast itself.
	if x, y := sym.near(f, 24, 20); !samePoint(Point{X: x, Y: y}, Point{X: 24, Y: 20}) {
		t.Errorf("the lamp went to %v, %v, wanting the mast at 24, 20", x, y)
	}

	// Aimed at the box's top left, where the art paints nothing, it goes
	// to the wire nearest there. The wire runs from 12,2 to 3,9 of the
	// data, whose points answer 7x + 9y = 102 in the data's own units.
	x, y := sym.near(f, 4, 4)
	if line := 7*x/2 + 9*y/2; line < 101.5 || line > 102.5 {
		t.Errorf("the lamp at %v, %v is off every wire the symbol draws", x, y)
	}
	if x < 6 || x > 24 || y < 4 || y > 18 {
		t.Errorf("the lamp at %v, %v is past the ends of the wire it answers", x, y)
	}
}

func TestSymbolReadsItsPathData(t *testing.T) {
	// The antenna of the test's screen: a mast, a pair of dipoles and a
	// base, written with absolute moves and lines.
	sym, err := parseSymbol("M12 2 L12 22 M3 9 L21 9 L12 2 L3 9 M7 22 L17 22")
	if err != nil {
		t.Fatal(err)
	}
	if got := sym.Box(); got != (Box{X: 3, Y: 2, W: 18, H: 20}) {
		t.Errorf("the data covers %v", got)
	}

	// Relative commands follow the pen, and a repeated set of parameters
	// needs no letter of its own.
	rel, err := parseSymbol("m10 10 l5 5 5 -5 h-10")
	if err != nil {
		t.Fatal(err)
	}
	if got := rel.Box(); got != (Box{X: 10, Y: 10, W: 10, H: 5}) {
		t.Errorf("the relative data covers %v", got)
	}
	if len(rel.cmds) != 4 || rel.cmds[0].op != symMove || rel.cmds[1].op != symLine {
		t.Errorf("the relative data made %d commands, not a move and its lines", len(rel.cmds))
	}
	if last := rel.cmds[3]; last.op != symLine || last.pts[0] != (Point{10, 10}) {
		t.Errorf("h-10 went to %+v, wanting the pen back where it started", last)
	}

	// A smooth curve mirrors the control point before it, and close comes
	// back to where the subpath began.
	curve, err := parseSymbol("M0 0 Q5 10 10 0 T20 0 Z")
	if err != nil {
		t.Fatal(err)
	}
	if got := curve.Box(); got != (Box{X: 0, Y: -10, W: 20, H: 20}) {
		t.Errorf("the mirrored curve covers %v, wanting its reflection above the axis", got)
	}
	if end := curve.cmds[len(curve.cmds)-1]; end.op != symClose {
		t.Error("Z did not close the subpath")
	}

	for _, d := range []string{"M 0 0 Q", "M", "", "M0 0 A5 5 0 0 1 9 9", "nonsense"} {
		if _, err := parseSymbol(d); err == nil {
			t.Errorf("%q parsed, and it should not", d)
		}
		if symbolPath(d) != nil {
			t.Errorf("%q came back as a symbol to draw", d)
		}
	}
}

func TestPathDataParsedOnce(t *testing.T) {
	const d = "M0 0 L10 10"
	first, second := symbolPath(d), symbolPath(d)
	if first != second {
		t.Error("the same path data parsed twice, so every frame rebuilds it")
	}
	if symbolPath("") != nil {
		t.Error("no data should not come back as a path")
	}
}

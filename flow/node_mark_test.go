package flow

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Where a node's marks sit, and how its rows are spread over it: the
// geometry a screen is measured by rather than the frames it draws.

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
	tt := ui.NewTester(func() {
		c := ui.Current()
		pal = DefaultPalette(ui.Untrack(c.Theme))
		Diagram(DiagramProps{Doc: doc, Values: Snapshot{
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
	quiet(t, tt)
}

package flow

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// 节点标记位置与行在框内的分布：几何度量，与帧绘制无关。

// TestOwnDotSitsOnItsShape 验状态灯落在形状内而非外包框角。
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

// TestQualityBadgeSitsBesideTheLamp 验质量徽章更大、在形状上且不与灯重叠。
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

// TestGridColumnsSpreadRowsOverTheirNode 验宽节点上 Grid 列数避免单行挤爆。
func TestGridColumnsSpreadRowsOverTheirNode(t *testing.T) {
	widths := []float32{64, 60, 62, 70, 66, 68}
	if got := gridColumns(widths, 246, 8); got != 3 {
		t.Errorf("rows up to 70 across a node 246 wide took %d columns, wanting 3", got)
	}
	// 列数不超过行数。
	if got := gridColumns(widths, 1000, 8); got != len(widths) {
		t.Errorf("six rows in room for twelve took %d columns", got)
	}
	// 单行超宽仍保留一列，不丢行。
	if got := gridColumns([]float32{400, 380}, 100, 8); got != 1 {
		t.Errorf("two rows too wide for their node took %d columns, wanting 1", got)
	}
}

// TestBracketJoinsTheRowsItIsOver 验括号线含中竖、横贯与各子行下垂。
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

// TestBracketStaysInsideItsFrame 验 Draw 在窗坐标下括号线画在框内而非 (0,0)。
func TestBracketStaysInsideItsFrame(t *testing.T) {
	doc := New("Test", 600, 300).
		Node("lock", ShapeGroup).At(200, 120, 240, 120).Title("Interlock").Rows(RowBracket).
		Dot("External", "lock.ext").Dot("Wind", "lock.wind").Dot("Door", "lock.door").
		MustDoc()
	var pal Palette
	tt := uitest.Open(t, func() {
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
	// 横线在标题下贯穿框宽，应有大量管线色像素。
	if n := painted(img, 210, 140, 220, 25, pal.Pipe); n < 100 {
		t.Errorf("the branch line gave %d pixels inside its frame", n)
	}
	if n := painted(img, 0, 0, 120, 40, pal.Pipe); n > 0 {
		t.Errorf("%d pixels of it were left at the window's corner", n)
	}
	quiet(t, tt)
}

package flow

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// A row's mini trend: the arithmetic that puts its readings in a box, and what
// drawing one costs a screen that is otherwise sitting still.

// A rising line of numbers rises on the screen, and one that never moved lies
// flat through the middle of its box rather than along its top or bottom.
func TestTrendPointsFillTheirBox(t *testing.T) {
	pts := trendPoints([]float64{0, 1, 2, 3}, 30, 8)
	if len(pts) != 4 {
		t.Fatalf("four readings drew %d points: %+v", len(pts), pts)
	}
	if pts[0].X != 0 || pts[3].X != 30 {
		t.Errorf("the line spans %v to %v across, not its whole box", pts[0].X, pts[3].X)
	}
	if pts[0].Y <= pts[3].Y {
		t.Errorf("a rising trend is drawn %v then %v down the box", pts[0].Y, pts[3].Y)
	}
	if pts[0].Y > 8 || pts[3].Y < 0 {
		t.Errorf("the line leaves its box: %v to %v", pts[0].Y, pts[3].Y)
	}

	flat := trendPoints([]float64{5, 5, 5, 5}, 30, 8)
	for i, p := range flat {
		if p.Y != flat[0].Y {
			t.Fatalf("a number that never moved is drawn at %v points: %+v", i, flat)
		}
	}
	if flat[0].Y == 0 || flat[0].Y == 8 {
		t.Errorf("a flat trend sits on the edge of its box at %v", flat[0].Y)
	}

	// One reading says nothing about shape, so it says "steady" across the
	// whole width rather than being a dot nobody sees.
	one := trendPoints([]float64{7}, 30, 8)
	if len(one) != 2 || one[0].Y != one[1].Y {
		t.Errorf("one reading drew %+v", one)
	}
	if got := trendPoints(nil, 30, 8); got != nil {
		t.Errorf("nothing to draw came back as %+v", got)
	}
}

// More readings than the box has pixels are thinned out, keeping the newest, so
// a row does not spend its frames on segments narrower than its own line.
func TestTrendPointsThinOutWhatWillNotFit(t *testing.T) {
	vals := make([]float64, 0, 400)
	for i := range 400 {
		vals = append(vals, float64(i))
	}
	pts := trendPoints(vals, 40, 8)
	if len(pts) > 60 {
		t.Errorf("400 readings drew %d points into 40 pixels", len(pts))
	}
	if pts[len(pts)-1].Y != 1 {
		t.Errorf("the thinned line stops at %v rather than at the newest reading", pts[len(pts)-1].Y)
	}
}

// A trend row is drawn from numbers the
// app swaps under it, and asks for no
// frames of its own: a screen whose only
// moving part is a sparkline of the last
// quarter hour still sits still once it has been given those numbers.
func TestTrendRowAsksNoFrames(t *testing.T) {
	doc := New("Board", 400, 160).
		Node("tide", ShapeRectRound).At(10, 10, 220, 120).Title("Tide").
		Value("Now", "tide.cm", "%.0f", "cm").
		Trend("Lately", "tide.cm", "%.0f", "cm").
		MustDoc()
	trend := []float64{2, 5, 4, 9}
	var view View
	tt := ui.NewTester(func(c *ui.Context) {
		doc.Nodes[0].Rows[1].Trend = trend
		Diagram(c, DiagramProps{
			Doc:    doc,
			View:   &view,
			Values: Snapshot{"tide.cm": {Number: 9, Valid: true, State: StateOn}},
		})
	}, 400, 200)
	if n := framesAt(tt); n > 3 {
		t.Errorf("a screen with a trend row asked for %d frames", n)
	}
	// The numbers change, the row changes with them, and nothing about that
	// costs a frame beyond the ones the app already meant to take.
	trend = []float64{9, 4, 5, 2, 2, 2, 8}
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
}

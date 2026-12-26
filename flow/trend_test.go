package flow

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
)

// 行内迷你趋势：归一化进框的算术，以及静态屏上绘制的帧成本。

// TestTrendPointsFillTheirBox 验上升线向上、平线在框中腰而非贴边。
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

	// 单点不足以表形状，整宽画水平「稳态」而非看不见的点。
	one := trendPoints([]float64{7}, 30, 8)
	if len(one) != 2 || one[0].Y != one[1].Y {
		t.Errorf("one reading drew %+v", one)
	}
	if got := trendPoints(nil, 30, 8); got != nil {
		t.Errorf("nothing to draw came back as %+v", got)
	}
}

// TestTrendPointsThinOutWhatWillNotFit 验超像素宽的读数留新去旧，避免画过密线段。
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

// TestTrendRowAsksNoFrames 验趋势行用外部换数绘制且不额外要帧。
func TestTrendRowAsksNoFrames(t *testing.T) {
	doc := New("Board", 400, 160).
		Node("tide", ShapeRectRound).At(10, 10, 220, 120).Title("Tide").
		Value("Now", "tide.cm", "%.0f", "cm").
		Trend("Lately", "tide.cm", "%.0f", "cm").
		MustDoc()
	trend := []float64{2, 5, 4, 9}
	var view View
	tt := uitest.Open(t, func() {
		doc.Nodes[0].Rows[1].Trend = trend
		Diagram(DiagramProps{
			Doc:    doc,
			View:   &view,
			Values: Snapshot{"tide.cm": {Number: 9, Valid: true, State: StateOn}},
		})
	}, 400, 200)
	if n := paintsAt(tt); n > 3 {
		t.Errorf("a screen with a trend row asked for %d frames", n)
	}
	// 数变行随之变，不超出应用本就要的帧。
	trend = []float64{9, 4, 5, 2, 2, 2, 8}
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	quiet(t, tt)
}

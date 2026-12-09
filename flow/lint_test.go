package flow

import (
	"testing"
)

// TestLintCatchesASlippedStage 验本应齐平的舞台错位时检出斜连。
func TestLintCatchesASlippedStage(t *testing.T) {
	stage := func(y float32) *Doc {
		return New("Test", 400, 200).
			Node("a", ShapeRect).At(10, 10, 100, 100).
			Node("b", ShapeRect).At(200, y, 100, 100).
			Link("a", SideRight, "b", SideLeft).
			MustDoc()
	}
	got := stage(15).Lint()
	if len(got) != 1 {
		t.Fatalf("a stage five units off level said %v, wanting one finding", got)
	}
	if got[0].Kind != FindingSlantHoriz || got[0].Delta != 5 {
		t.Errorf("the finding is %v, wanting a slant of five units", got[0])
	}
	if len(got[0].Nodes) != 2 || got[0].Nodes[0] != "a" || got[0].Nodes[1] != "b" {
		t.Errorf("the finding points at %v, not at the two stages it joins", got[0].Nodes)
	}
	// 对齐则无事可报。
	if out := stage(10).Lint(); len(out) != 0 {
		t.Errorf("stages on one line said %v", out)
	}
	// 故意的大坡度不告警，只盯近水平的手误。
	if out := stage(100).Lint(); len(out) != 0 {
		t.Errorf("a slope someone meant to draw said %v", out)
	}
	// 正交布线按轴拐弯，端口位置不算斜率问题。
	steps := New("Test", 400, 200).
		Node("a", ShapeRect).At(10, 10, 100, 100).
		Node("b", ShapeRect).At(200, 15, 100, 100).
		Link("a", SideRight, "b", SideLeft).Route(RouteOrthogonal).
		MustDoc()
	if out := steps.Lint(); len(out) != 0 {
		t.Errorf("a pipe that routes itself said %v", out)
	}
	// 画在画布某点上的引线也不参与斜率检查。
	lead := New("Test", 400, 200).
		Node("a", ShapeRect).At(10, 10, 100, 100).
		Lead(Port{Node: "a", Side: SideRight}, PointAt(300, 15)).
		MustDoc()
	if out := lead.Lint(); len(out) != 0 {
		t.Errorf("a lead to nowhere in particular said %v", out)
	}
}

// TestLintCatchesALeadMissingItsFrame 验竖向引线应落在正下方框却偏了几单位。
func TestLintCatchesALeadMissingItsFrame(t *testing.T) {
	drop := func(x float32) *Doc {
		return New("Test", 400, 300).
			Node("a", ShapeRect).At(100, 10, 100, 60).
			Node("b", ShapeRect).At(x, 200, 100, 60).
			Link("a", SideBottom, "b", SideTop).
			MustDoc()
	}
	got := drop(104).Lint()
	if len(got) != 1 || got[0].Kind != FindingSlantVert || got[0].Delta != 4 {
		t.Errorf("centers four units apart said %v, wanting a vertical slant of four", got)
	}
	if out := drop(100).Lint(); len(out) != 0 {
		t.Errorf("a lead that lands straight said %v", out)
	}
}

// TestLintCatchesBoxesDrawnOnEachOther 验两框叠放报重叠；框内与贴边不算。
func TestLintCatchesBoxesDrawnOnEachOther(t *testing.T) {
	pair := func(x float32, shape ShapeKind) *Doc {
		return New("Test", 400, 200).
			Node("a", ShapeRect).At(10, 10, 100, 100).
			Node("b", shape).At(x, 10, 100, 100).
			MustDoc()
	}
	got := pair(60, ShapeRect).Lint()
	if len(got) != 1 || got[0].Kind != FindingOverlap {
		t.Fatalf("half a box on top of the other said %v, wanting one finding", got)
	}
	if got[0].Delta < 0.45 || got[0].Delta > 0.55 {
		t.Errorf("the overlap is reported as %.2f, wanting half", got[0].Delta)
	}
	// 并排或仅贴边均通过。
	if out := pair(110, ShapeRect).Lint(); len(out) != 0 {
		t.Errorf("boxes that do not cover each other said %v", out)
	}
	if out := pair(110, ShapeGroup).Lint(); len(out) != 0 {
		t.Errorf("a frame's edge touching a stage said %v", out)
	}
	// ShapeGroup 框住子件，覆盖不算重叠。
	if out := pair(60, ShapeGroup).Lint(); len(out) != 0 {
		t.Errorf("a frame over its part said %v", out)
	}
	// 隐藏节点不参与重叠判定。
	hidden := New("Test", 400, 200).
		Node("a", ShapeRect).At(10, 10, 100, 100).
		Node("b", ShapeRect).At(60, 10, 100, 100).Hidden(true).
		MustDoc()
	if out := hidden.Lint(); len(out) != 0 {
		t.Errorf("a hidden node said %v", out)
	}
}

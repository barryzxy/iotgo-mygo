package flow

import (
	"testing"
)

// A row of stages that should stand on one
// line is drawn with one of them a
// few units off, and the pipe between them comes out a slow slope nobody
// designed. Nothing about the picture says so, so the check is here.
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
	// On the line, nothing is worth saying.
	if out := stage(10).Lint(); len(out) != 0 {
		t.Errorf("stages on one line said %v", out)
	}
	// A slope of ninety units was drawn that way on purpose; only the
	// near-miss of a hand is worth a look.
	if out := stage(100).Lint(); len(out) != 0 {
		t.Errorf("a slope someone meant to draw said %v", out)
	}
	// A pipe that turns on the axes is drawn in steps, so where its ports
	// are is not the slope's business.
	steps := New("Test", 400, 200).
		Node("a", ShapeRect).At(10, 10, 100, 100).
		Node("b", ShapeRect).At(200, 15, 100, 100).
		Link("a", SideRight, "b", SideLeft).Route(RouteOrthogonal).
		MustDoc()
	if out := steps.Lint(); len(out) != 0 {
		t.Errorf("a pipe that routes itself said %v", out)
	}
	// Nor is a lead that ends at a
	// place on the canvas rather than at a
	// stage's side.
	lead := New("Test", 400, 200).
		Node("a", ShapeRect).At(10, 10, 100, 100).
		Lead(Port{Node: "a", Side: SideRight}, PointAt(300, 15)).
		MustDoc()
	if out := lead.Lint(); len(out) != 0 {
		t.Errorf("a lead to nowhere in particular said %v", out)
	}
}

// The same slip up or down a column: a check's lead is meant to fall
// straight onto the frame under it and lands a few units to the side.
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

// Two boxes drawn on top of each other is a screen whose author put one
// down beside the other and missed. A frame holding its parts, and boxes
// that only touch along an edge, are neither of them a problem.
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
	// Side by side, and touching along one edge, are both fine.
	if out := pair(110, ShapeRect).Lint(); len(out) != 0 {
		t.Errorf("boxes that do not cover each other said %v", out)
	}
	if out := pair(110, ShapeGroup).Lint(); len(out) != 0 {
		t.Errorf("a frame's edge touching a stage said %v", out)
	}
	// A frame is drawn around what it holds, so covering it is its job.
	if out := pair(60, ShapeGroup).Lint(); len(out) != 0 {
		t.Errorf("a frame over its part said %v", out)
	}
	// A node left off the screen is nobody's overlap.
	hidden := New("Test", 400, 200).
		Node("a", ShapeRect).At(10, 10, 100, 100).
		Node("b", ShapeRect).At(60, 10, 100, 100).Hidden(true).
		MustDoc()
	if out := hidden.Lint(); len(out) != 0 {
		t.Errorf("a hidden node said %v", out)
	}
}

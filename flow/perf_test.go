package flow

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// paintsAt counts the frames a view laid out or painted over a second of
// still input, after it has been shown and left to settle its own size. A
// drawing that asks for a frame every so often (a pipe carrying, a record
// turning) is heard here rather than through FrameRequested, which says
// nothing of a painting waiting on a timer.
func paintsAt(tt *ui.Tester) int {
	tt.Frame()
	tt.Advance(time.Second)
	before := tt.Stats().Frames
	tt.Advance(time.Second)
	return tt.Stats().Frames - before
}

// screenOf is a screen of the test's own: nodes, pipes, and what runs
// through them.
func screenOf(flow FlowKind) *Doc {
	return New("Test", 800, 400).
		Node("in", ShapeRectRound).At(20, 40, 150, 110).Title("Oscillator").
		Dot("Power", "in.p15").
		Node("buf", ShapeTriangle).At(210, 30, 200, 140).Title("Buffer").Status("buf.state").
		Node("out", ShapeTrapezoid).At(450, 40, 180, 120).Title("Final").
		Link("in", SideRight, "buf", SideLeft).Flow(flow).Tag("link.main").
		Link("buf", SideRight, "out", SideLeft).Flow(flow).
		MustDoc()
}

// A screen with nothing moving in it asks for no frames: it paints once,
// and then the window is left alone until the data says something.
func TestStillScreenAsksNoFrames(t *testing.T) {
	var view View
	tt := ui.NewTester(func() {
		Diagram(DiagramProps{Doc: screenOf(FlowNone), View: &view})
	}, 400, 200)
	// The few are the frames that settle the fit and take the first of them
	// in; after that a still screen asks for nothing.
	if n := paintsAt(tt); n > 3 {
		t.Errorf("a still screen asked for %d frames", n)
	}
	quiet(t, tt)
}

// A pipe that carries is worth redrawing: the dash has to move, and a
// screen that asked for nothing would freeze it in place. The comet of a
// glowing pipe is the same promise, drawn the other way.
func TestFlowingScreenAsksFrames(t *testing.T) {
	for _, flow := range []FlowKind{FlowForward, FlowPulse, FlowGlow} {
		var view View
		tt := ui.NewTester(func() {
			Diagram(DiagramProps{
				Doc:    screenOf(flow),
				View:   &view,
				Values: Snapshot{"link.main": {State: StateOn, Valid: true}},
			})
		}, 400, 200)
		if n := paintsAt(tt); n < 20 {
			t.Errorf("a screen with flow %d painted only %d frames in a second", flow, n)
		}
		quiet(t, tt)
	}
}

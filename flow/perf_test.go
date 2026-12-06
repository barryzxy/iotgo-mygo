package flow

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// framesAt counts the frames a view asks for over a second of still input,
// after it has been shown and left to settle its own size.
func framesAt(tt *ui.Tester) int {
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	asked := 0
	for range 60 {
		tt.Advance(time.Second / 60)
		if tt.FramePending() {
			asked++
			tt.Frame()
		}
	}
	return asked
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
	tt := ui.NewTester(func(c *ui.Context) {
		Diagram(c, DiagramProps{Doc: screenOf(FlowNone), View: &view})
	}, 400, 200)
	// The three are the two that settle the fit, once, and the one that
	// follows the last of them.
	if n := framesAt(tt); n > 3 {
		t.Errorf("a still screen asked for %d frames", n)
	}
}

// A pipe that carries is worth redrawing: the dash has to move, and a
// screen that asked for nothing would freeze it in place. The comet of a
// glowing pipe is the same promise, drawn the other way.
func TestFlowingScreenAsksFrames(t *testing.T) {
	for _, flow := range []FlowKind{FlowForward, FlowPulse, FlowGlow} {
		var view View
		tt := ui.NewTester(func(c *ui.Context) {
			Diagram(c, DiagramProps{
				Doc:    screenOf(flow),
				View:   &view,
				Values: Snapshot{"link.main": {State: StateOn, Valid: true}},
			})
		}, 400, 200)
		if n := framesAt(tt); n < 20 {
			t.Errorf("a screen with flow %d asked for only %d frames", flow, n)
		}
	}
}

package flow

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// paintsAt 统计静止输入下一秒内 View 布局/绘制的帧数（已展示并定型后）。
// 依赖定时器的动效（载流、转动）由此测得，而非 FrameRequested。
func paintsAt(tt *ui.Tester) int {
	tt.Frame()
	tt.Advance(time.Second)
	before := tt.Stats().Frames
	tt.Advance(time.Second)
	return tt.Stats().Frames - before
}

// screenOf 返回带节点、连线和指定 Flow 的测试用 Doc。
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

// TestStillScreenAsksNoFrames 验无动效画面除首绘外不再要帧。
func TestStillScreenAsksNoFrames(t *testing.T) {
	var view View
	tt := uitest.Open(t, func() {
		Diagram(DiagramProps{Doc: screenOf(FlowNone), View: &view})
	}, 400, 200)
	// 前几帧用于适配与首绘；之后静止画面不再索要帧。
	if n := paintsAt(tt); n > 3 {
		t.Errorf("a still screen asked for %d frames", n)
	}
	quiet(t, tt)
}

// TestFlowingScreenAsksFrames 验载流/脉冲/发光连线需持续重绘。
func TestFlowingScreenAsksFrames(t *testing.T) {
	for _, flow := range []FlowKind{FlowForward, FlowPulse, FlowGlow} {
		var view View
		tt := uitest.Open(t, func() {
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

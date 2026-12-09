package flow

import "testing"

// TestCameraRoundTrip 验点在屏幕与世界空间往返不变。
func TestCameraRoundTrip(t *testing.T) {
	c := Camera{Pan: Pt{X: 30, Y: -12}, Zoom: 2.5}
	want := Pt{X: 7, Y: 9}
	got := c.ToWorld(c.ToScreen(want))
	if got != want {
		t.Fatalf("round trip = %+v, want %+v", got, want)
	}
}

// TestZoomAtHoldsFocus 验 ZoomAt 保持焦点世界点不动。
func TestZoomAtHoldsFocus(t *testing.T) {
	c := Default()
	focus := Pt{X: 100, Y: 40}
	before := c.ToWorld(focus)
	after := c.ZoomAt(1.8, focus).ToWorld(focus)
	if before != after {
		t.Fatalf("focus drifted %+v -> %+v", before, after)
	}
}

// TestCubicAtEndpoints 验 CubicAt 在 t=0、1 返回端点。
func TestCubicAtEndpoints(t *testing.T) {
	p0, c1, c2, p1 := Pt{X: 0}, Pt{X: 3, Y: 6}, Pt{X: 9, Y: 6}, Pt{X: 12, Y: 4}
	if CubicAt(p0, c1, c2, p1, 0) != p0 {
		t.Errorf("t=0 != p0")
	}
	if CubicAt(p0, c1, c2, p1, 1) != p1 {
		t.Errorf("t=1 != p1")
	}
}

// TestSampleCubicCount 验 SampleCubic 比步数多一个点。
func TestSampleCubicCount(t *testing.T) {
	pts := SampleCubic(Pt{}, Pt{X: 1}, Pt{X: 2}, Pt{X: 3}, 5)
	if len(pts) != 6 {
		t.Fatalf("sample len = %d, want 6", len(pts))
	}
}

// TestRouteStraight 验 EdgeStraight 路由只有两端点。
func TestRouteStraight(t *testing.T) {
	pts := Route(EdgeStraight, Pt{X: 1, Y: 2}, Pt{X: 8, Y: 9}, 8)
	if len(pts) != 2 || pts[0].X != 1 || pts[1].Y != 9 {
		t.Fatalf("straight route = %+v", pts)
	}
}

// TestRouteStep 验 EdgeStep 路由在中间插入两个拐点。
func TestRouteStep(t *testing.T) {
	pts := Route(EdgeStep, Pt{X: 0, Y: 0}, Pt{X: 10, Y: 4}, 8)
	if len(pts) != 4 || pts[1].X != 5 || pts[2].Y != 4 {
		t.Fatalf("step route = %+v", pts)
	}
}

// TestInRect 验 InRect 接受内部点、拒绝外部点。
func TestInRect(t *testing.T) {
	if !InRect(Pt{X: 5, Y: 5}, Pt{}, Pt{X: 10, Y: 10}) {
		t.Errorf("inside point rejected")
	}
	if InRect(Pt{X: 11, Y: 5}, Pt{}, Pt{X: 10, Y: 10}) {
		t.Errorf("outside point accepted")
	}
}

// TestHistoryUndoToStart 验 History 撤销至首状态后停止。
func TestHistoryUndoToStart(t *testing.T) {
	h := NewHistory[int](10)
	for _, v := range []int{1, 2, 3} {
		h.Push(v)
	}
	if h.Undo() != 2 || h.Undo() != 1 {
		t.Errorf("undo sequence wrong")
	}
	if h.CanUndo() || h.Undo() != 1 {
		t.Errorf("undo past start should hold")
	}
}

// TestHistoryPushDropsRedo 验撤销后 Push 清空重做分支。
func TestHistoryPushDropsRedo(t *testing.T) {
	h := NewHistory[int](10)
	h.Push(1)
	h.Push(2)
	h.Undo()
	if !h.CanRedo() {
		t.Fatalf("redo expected before push")
	}
	h.Push(9)
	if h.CanRedo() || h.Current() != 9 {
		t.Errorf("push should clear redo, current 9")
	}
}

// TestHistoryLimit 验 History 超限时丢弃最旧状态。
func TestHistoryLimit(t *testing.T) {
	h := NewHistory[int](3)
	for _, v := range []int{1, 2, 3, 4} {
		h.Push(v)
	}
	if len(h.past) != 3 || h.Undo() != 3 {
		t.Fatalf("limit past = %v", h.past)
	}
}

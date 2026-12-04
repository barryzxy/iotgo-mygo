package flow

import "testing"

// Camera round-trips a point through screen and world space.
func TestCameraRoundTrip(t *testing.T) {
	c := Camera{Pan: Pt{X: 30, Y: -12}, Zoom: 2.5}
	want := Pt{X: 7, Y: 9}
	got := c.ToWorld(c.ToScreen(want))
	if got != want {
		t.Fatalf("round trip = %+v, want %+v", got, want)
	}
}

// ZoomAt holds the focused world point fixed.
func TestZoomAtHoldsFocus(t *testing.T) {
	c := Default()
	focus := Pt{X: 100, Y: 40}
	before := c.ToWorld(focus)
	after := c.ZoomAt(1.8, focus).ToWorld(focus)
	if before != after {
		t.Fatalf("focus drifted %+v -> %+v", before, after)
	}
}

// CubicAt returns the endpoints at t zero and one.
func TestCubicAtEndpoints(t *testing.T) {
	p0, c1, c2, p1 := Pt{X: 0}, Pt{X: 3, Y: 6}, Pt{X: 9, Y: 6}, Pt{X: 12, Y: 4}
	if CubicAt(p0, c1, c2, p1, 0) != p0 {
		t.Errorf("t=0 != p0")
	}
	if CubicAt(p0, c1, c2, p1, 1) != p1 {
		t.Errorf("t=1 != p1")
	}
}

// SampleCubic yields one more point than its step count.
func TestSampleCubicCount(t *testing.T) {
	pts := SampleCubic(Pt{}, Pt{X: 1}, Pt{X: 2}, Pt{X: 3}, 5)
	if len(pts) != 6 {
		t.Fatalf("sample len = %d, want 6", len(pts))
	}
}

// Route straight returns only the two endpoints.
func TestRouteStraight(t *testing.T) {
	pts := Route(EdgeStraight, Pt{X: 1, Y: 2}, Pt{X: 8, Y: 9}, 8)
	if len(pts) != 2 || pts[0].X != 1 || pts[1].Y != 9 {
		t.Fatalf("straight route = %+v", pts)
	}
}

// Route step inserts two corner points between the ends.
func TestRouteStep(t *testing.T) {
	pts := Route(EdgeStep, Pt{X: 0, Y: 0}, Pt{X: 10, Y: 4}, 8)
	if len(pts) != 4 || pts[1].X != 5 || pts[2].Y != 4 {
		t.Fatalf("step route = %+v", pts)
	}
}

// InRect accepts inside points and rejects outside ones.
func TestInRect(t *testing.T) {
	if !InRect(Pt{X: 5, Y: 5}, Pt{}, Pt{X: 10, Y: 10}) {
		t.Errorf("inside point rejected")
	}
	if InRect(Pt{X: 11, Y: 5}, Pt{}, Pt{X: 10, Y: 10}) {
		t.Errorf("outside point accepted")
	}
}

// History undoes back to the first state and stops.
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

// Push after undo clears the redo branch.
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

// History drops the oldest state past its limit.
func TestHistoryLimit(t *testing.T) {
	h := NewHistory[int](3)
	for _, v := range []int{1, 2, 3, 4} {
		h.Push(v)
	}
	if len(h.past) != 3 || h.Undo() != 3 {
		t.Fatalf("limit past = %v", h.past)
	}
}

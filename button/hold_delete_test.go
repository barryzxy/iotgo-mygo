package button

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
)

func TestHoldDelete(t *testing.T) {
	fired := 0
	tt := uitest.Open(t, func() {
		HoldDelete(func() { fired++ }, HoldDeleteOptions{Hold: 200 * time.Millisecond})
	}, 200, 80)
	r, ok := tt.Find("Delete")
	if !ok {
		t.Fatal("Delete button missing")
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2

	// Releasing early drains the fill and never fires.
	pressXY(tt, cx, cy)
	tt.Advance(80 * time.Millisecond)
	releaseXY(tt, cx, cy)
	tt.Advance(300 * time.Millisecond)
	if fired != 0 {
		t.Errorf("early release fired %d times", fired)
	}
	if _, ok := tt.Find("Delete"); !ok {
		t.Error("early release should not switch to Deleted")
	}

	// Holding past the threshold fires exactly once and latches "Deleted".
	pressXY(tt, cx, cy)
	tt.Advance(500 * time.Millisecond)
	if fired != 1 {
		t.Errorf("full hold fired %d times, want 1", fired)
	}
	releaseXY(tt, cx, cy)
	tt.Frame()
	if _, ok := tt.Find("deleted"); !ok {
		t.Error("did not latch Deleted after firing")
	}
	quiet(t, tt)
}

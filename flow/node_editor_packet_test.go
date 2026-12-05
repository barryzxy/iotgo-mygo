package flow

import (
	"math"
	"testing"
	"time"
)

// pointAt puts a packet at the ends and middle of a straight path.
func TestPointAtOnSegment(t *testing.T) {
	pts := [][2]float32{{0, 0}, {100, 0}}
	if x, _ := pointAt(pts, 0); x != 0 {
		t.Errorf("t=0 gave x=%v, want 0", x)
	}
	if x, _ := pointAt(pts, 1); x != 100 {
		t.Errorf("t=1 gave x=%v, want 100", x)
	}
	if x, _ := pointAt(pts, 0.5); x != 50 {
		t.Errorf("t=0.5 gave x=%v, want 50", x)
	}
}

// pointAt walks a bend by length, so the far L leg is not skipped.
func TestPointAtAcrossBend(t *testing.T) {
	pts := [][2]float32{{0, 0}, {10, 0}, {10, 10}}
	x, y := pointAt(pts, 0.75)
	if math.Abs(float64(x)-10) > 0.01 || math.Abs(float64(y)-5) > 0.01 {
		t.Errorf("t=0.75 gave (%v,%v), want (10,5)", x, y)
	}
}

// packetPhase stays in [0,1) and separates edges by seed so they do not sync.
func TestPacketPhaseRangeAndSeed(t *testing.T) {
	now := time.Unix(0, 1_500_000_000)
	for seed := 0; seed < 5; seed++ {
		p := packetPhase(now, seed)
		if p < 0 || p >= 1 {
			t.Fatalf("phase seed %d = %v, want in [0,1)", seed, p)
		}
	}
	if packetPhase(now, 0) == packetPhase(now, 1) {
		t.Error("distinct seeds gave the same phase")
	}
}

// wrapPhase folds the negative tail offset back into [0,1).
func TestWrapPhaseFolds(t *testing.T) {
	if got := wrapPhase(-0.1); got < 0.89 || got > 0.91 {
		t.Errorf("wrapPhase(-0.1) = %v, want ~0.9", got)
	}
	if got := wrapPhase(1.2); got < 0.19 || got > 0.21 {
		t.Errorf("wrapPhase(1.2) = %v, want ~0.2", got)
	}
}

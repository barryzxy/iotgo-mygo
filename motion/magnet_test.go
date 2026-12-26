package motion

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// TestMagnetRangeFalloff checks the pull decays to nothing past Range, so a
// far pointer leaves the content at rest instead of dragging it.
func TestMagnetRangeFalloff(t *testing.T) {
	tt := uitest.Open(t, padded(func() {
		Magnet(func() { dot() }, MagnetOptions{Range: 60, Intensity: 0.9})
	}), 400, 400)
	r := find(t, tt, "dot")

	// Pointer far from the dot center: past Range, so no movement.
	tt.MoveTo(ui.Point{X: 20, Y: 20})
	tt.Frame()
	tt.Advance(time.Second)
	if p := find(t, tt, "dot"); abs(p.X-r.X) > 0.6 || abs(p.Y-r.Y) > 0.6 {
		t.Errorf("pulled beyond range: %v from rest %v", p, r)
	}

	// Pointer just left of the dot: inside Range, so it drifts toward it.
	tt.MoveTo(ui.Point{X: r.X - 18, Y: r.Y})
	tt.Frame()
	tt.Advance(time.Second)
	if p := find(t, tt, "dot"); p.X >= r.X {
		t.Errorf("not pulled within range: %v from %v", p, r)
	}
	quiet(t, tt)

}

// TestMagnetNilContent checks a missing content callback fails loudly early.
func TestMagnetNilContent(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil content did not panic")
		}
	}()
	tt := uitest.Open(t, func() { Magnet(nil, MagnetOptions{}) }, 100, 100)
	tt.Frame()
	quiet(t, tt)

}

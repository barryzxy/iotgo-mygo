package motion

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestTextRollRenders checks glyphs show on mount and the wave settles still.
func TestTextRollRenders(t *testing.T) {
	tt := uitest.Open(t, func() {
		TextRoll("Hi", TextRollOptions{})
	}, 200, 80)
	tt.Frame()
	if !tt.HasText("H") || !tt.HasText("i") {
		t.Fatalf("glyphs missing: %q", tt.Texts())
	}
	for i := 0; i < 6; i++ {
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
	}
	quiet(t, tt)

}

// TestTextRollTriggerHover checks a Trigger bump, hover restart and empty text.
func TestTextRollTriggerHover(t *testing.T) {
	trig := 0
	tt := uitest.Open(t, func() {
		TextRoll("Go", TextRollOptions{Trigger: trig, Color: s.Hex("#010203")})
		TextRoll("", TextRollOptions{})
	}, 200, 80)
	tt.Frame()
	trig++
	tt.Frame()
	tt.MoveTo(ui.Point{X: 20, Y: 20})
	tt.Frame()
	quiet(t, tt)

}

// TestEaseRollBounds checks the easing clamps below zero and above one.
func TestEaseRollBounds(t *testing.T) {
	if easeRoll(-1) != 0 || easeRoll(2) != 1 || easeRoll(0) != 0 || easeRoll(1) != 1 {
		t.Errorf("easeRoll not clamped: %v %v", easeRoll(-1), easeRoll(2))
	}
	if mid := easeRoll(0.5); mid < 0.4 || mid > 0.6 {
		t.Errorf("easeRoll midpoint off: %v", mid)
	}
}

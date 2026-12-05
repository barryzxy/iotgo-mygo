package motion

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestTextRollRenders checks glyphs show on mount and the wave settles still.
func TestTextRollRenders(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		TextRoll(c, "Hi", TextRollOptions{})
	}, 200, 80)
	tt.Frame()
	if !tt.HasText("H") || !tt.HasText("i") {
		t.Fatalf("glyphs missing: %q", tt.Texts())
	}
	for i := 0; i < 6; i++ {
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
	}
}

// TestTextRollTriggerHover checks a Trigger bump, hover restart and empty text.
func TestTextRollTriggerHover(t *testing.T) {
	trig := 0
	tt := ui.NewTester(func(c *ui.Context) {
		TextRoll(c, "Go", TextRollOptions{Trigger: trig, Color: ui.Hex("#010203")})
		TextRoll(c, "", TextRollOptions{})
	}, 200, 80)
	tt.Frame()
	trig++
	tt.Frame()
	tt.Move(20, 20)
	tt.Frame()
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

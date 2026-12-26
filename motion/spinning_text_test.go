package motion

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
)

// TestSpinningTextRenders checks glyphs appear and frames keep the ring alive.
func TestSpinningTextRenders(t *testing.T) {
	tt := uitest.Open(t, func() {
		SpinningText("AB CD", SpinningTextOptions{})
	}, 200, 200)
	tt.Frame()
	if !tt.HasText("A") || !tt.HasText("B") {
		t.Fatalf("glyphs missing: %q", tt.Texts())
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	quiet(t, tt)

}

// TestSpinningTextReverseEmpty checks knobs and an empty string never panic.
func TestSpinningTextReverseEmpty(t *testing.T) {
	tt := uitest.Open(t, func() {
		SpinningText("Z", SpinningTextOptions{Reverse: true, Duration: time.Second,
			Radius: 30, FontSize: 16, FontWeight: 700, Color: s.Hex("#123456")})
		SpinningText("", SpinningTextOptions{})
	}, 200, 200)
	tt.Frame()
	if !tt.HasText("Z") {
		t.Errorf("styled glyph lost: %q", tt.Texts())
	}
	quiet(t, tt)

}

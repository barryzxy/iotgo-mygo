package motion

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestBorderTrailRenders checks the card shows its content and survives frames.
func TestBorderTrailRenders(t *testing.T) {
	tt := uitest.Open(t, func() {
		BorderTrail(BorderTrailOptions{}, func() {
			ui.Text("trail-body")
		})
	}, 240, 120)
	tt.Frame()
	if !tt.HasText("trail-body") {
		t.Fatalf("content missing: %q", tt.Texts())
	}
	for i := 0; i < 4; i++ {
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
	}
	quiet(t, tt)

}

// TestBorderTrailReverseDefaults checks the non-default knobs render too.
func TestBorderTrailReverseDefaults(t *testing.T) {
	tt := uitest.Open(t, func() {
		BorderTrail(BorderTrailOptions{
			Reverse: true, Duration: time.Second, BorderWidth: 3, Radius: 20,
			TrailColor: s.Hex("#123456"), PeakColor: s.Hex("#abcdef"),
			Background: s.Hex("#012345"), Padding: 8,
		}, func() { ui.Text("rev") })
	}, 200, 100)
	tt.Frame()
	if !tt.HasText("rev") {
		t.Errorf("reverse variant lost content: %q", tt.Texts())
	}
	quiet(t, tt)

}

// TestBorderTrailNeedsContent checks a nil body fails loudly.
func TestBorderTrailNeedsContent(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil content did not panic")
		}
	}()
	uitest.Open(t, func() {
		BorderTrail(BorderTrailOptions{}, nil)
	}, 100, 100).Frame()
}

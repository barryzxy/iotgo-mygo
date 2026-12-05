package motion

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestBorderTrailRenders checks the card shows its content and survives frames.
func TestBorderTrailRenders(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		BorderTrail(c, BorderTrailOptions{}, func() {
			ui.Text(c, "trail-body")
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
}

// TestBorderTrailReverseDefaults checks the non-default knobs render too.
func TestBorderTrailReverseDefaults(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		BorderTrail(c, BorderTrailOptions{
			Reverse: true, Duration: time.Second, BorderWidth: 3, Radius: 20,
			TrailColor: ui.Hex("#123456"), PeakColor: ui.Hex("#abcdef"),
			Background: ui.Hex("#012345"), Padding: 8,
		}, func() { ui.Text(c, "rev") })
	}, 200, 100)
	tt.Frame()
	if !tt.HasText("rev") {
		t.Errorf("reverse variant lost content: %q", tt.Texts())
	}
}

// TestBorderTrailNeedsContent checks a nil body fails loudly.
func TestBorderTrailNeedsContent(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil content did not panic")
		}
	}()
	ui.NewTester(func(c *ui.Context) {
		BorderTrail(c, BorderTrailOptions{}, nil)
	}, 100, 100).Frame()
}

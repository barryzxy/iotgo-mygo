package motion

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestMorphingPopoverToggle checks a tap flips the host open flag and reveals
// the anchored panel content.
func TestMorphingPopoverToggle(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		MorphingPopover(c, &open, "Add", func() {
			ui.Text(c, "panel-body").FontSize(12)
		}, MorphingPopoverOptions{})
	}, 320, 240)
	tt.Frame()
	if open {
		t.Fatal("open before any tap")
	}
	if tt.HasText("panel-body") {
		t.Fatal("panel content shown while closed")
	}
	if err := tt.Click("Add"); err != nil {
		t.Fatalf("trigger tap failed: %v", err)
	}
	for i := 0; i < 8; i++ {
		tt.Advance(60 * time.Millisecond)
		tt.Frame()
	}
	if !open {
		t.Errorf("tap did not open: %q", tt.Texts())
	}
	if !tt.HasText("panel-body") {
		t.Errorf("panel body missing after open: %q", tt.Texts())
	}
}

// TestMorphingPopoverNilOpen checks a nil host still renders the trigger.
func TestMorphingPopoverNilOpen(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		MorphingPopover(c, nil, "Menu", func() {}, MorphingPopoverOptions{Width: 200})
	}, 240, 120)
	tt.Frame()
	if !tt.HasText("Menu") {
		t.Errorf("trigger label missing: %q", tt.Texts())
	}
}

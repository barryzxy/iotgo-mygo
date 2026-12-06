package motion

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// TestMorphingDialogOpenClose checks the card tap morphs the modal open and
// the close glyph collapses it again.
func TestMorphingDialogOpenClose(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		MorphingDialog(c, &open,
			func() { ui.Text(c, "Preview").FontSize(13) },
			func() { ui.Text(c, "Detail-body").FontSize(13) },
			MorphingDialogOptions{},
		)
	}, 480, 360)
	tt.Frame()
	if tt.HasText("Detail-body") {
		t.Fatal("modal body shown before open")
	}
	before := baseline()
	if err := tt.Click("Preview"); err != nil {
		t.Fatalf("card tap failed: %v", err)
	}
	for i := 0; i < 8; i++ {
		tt.Advance(60 * time.Millisecond)
		tt.Frame()
	}
	if !open {
		t.Fatalf("card tap left open=false: %q", tt.Texts())
	}
	if !tt.HasText("Detail-body") {
		t.Errorf("body missing while open: %q", tt.Texts())
	}
	if _, ok := tt.Find("close"); !ok {
		t.Errorf("close glyph missing while open: %q", tt.Texts())
	}
	cues(t, before, sound.Open)
	before = baseline()
	if err := tt.Click("close"); err != nil {
		t.Fatalf("close tap failed: %v", err)
	}
	tt.Frame()
	if open {
		t.Error("close tap did not clear the open flag")
	}
	cues(t, before, sound.Close)
}

// TestMorphingDialogNilOpen checks a nil host still renders the card trigger.
func TestMorphingDialogNilOpen(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		MorphingDialog(c, nil,
			func() { ui.Text(c, "Card").FontSize(13) },
			func() {},
			MorphingDialogOptions{},
		)
	}, 240, 120)
	tt.Frame()
	if !tt.HasText("Card") {
		t.Errorf("card trigger missing: %q", tt.Texts())
	}
}

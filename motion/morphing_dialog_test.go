package motion

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestMorphingDialogOpenClose checks the card tap morphs the modal open and
// the close glyph collapses it again.
func TestMorphingDialogOpenClose(t *testing.T) {
	open := false
	tt := uitest.Open(t, func() {
		MorphingDialog(&open,
			func() { ui.Text("Preview").Style(s.FontSize(13)) },
			func() { ui.Text("Detail-body").Style(s.FontSize(13)) },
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
	quiet(t, tt)

}

// TestMorphingDialogDismissed checks the ways out that never touch the glyph
// still sound a leaving, since the chime rides the flag and not the button.
func TestMorphingDialogDismissed(t *testing.T) {
	open := false
	tt := uitest.Open(t, func() {
		MorphingDialog(&open,
			func() { ui.Text("Preview").Style(s.FontSize(13)) },
			func() { ui.Text("Detail-body").Style(s.FontSize(13)) },
			MorphingDialogOptions{},
		)
	}, 480, 360)
	tt.Frame()
	before := baseline()
	click(t, tt, "Preview")
	tt.Frame()
	cues(t, before, sound.Open)
	before = baseline()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open {
		t.Error("escape did not dismiss the modal")
	}
	cues(t, before, sound.Close)
	// The host opening it is a transition, as is a press on the scrim.
	before = baseline()
	open = true
	tt.Frame()
	cues(t, before, sound.Open)
	before = baseline()
	tt.ClickAt(ui.Point{X: 5, Y: 5})
	tt.Frame()
	if open {
		t.Error("a press on the backdrop left the modal up")
	}
	cues(t, before, sound.Close)
	// A host closing a card that is already folded is not a transition.
	before = baseline()
	tt.Frame()
	cues(t, before)
	quiet(t, tt)

}

// TestMorphingDialogNilOpen checks a nil host still renders the card trigger.
func TestMorphingDialogNilOpen(t *testing.T) {
	tt := uitest.Open(t, func() {
		MorphingDialog(nil,
			func() { ui.Text("Card").Style(s.FontSize(13)) },
			func() {},
			MorphingDialogOptions{},
		)
	}, 240, 120)
	tt.Frame()
	if !tt.HasText("Card") {
		t.Errorf("card trigger missing: %q", tt.Texts())
	}
	quiet(t, tt)

}

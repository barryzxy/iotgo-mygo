package choice

import (
	"slices"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// TestSelectPopupCues checks the face sounds the popup arriving and leaving,
// however it left: chosen, or folded by the escape key.
func TestSelectPopupCues(t *testing.T) {
	one := "a"
	tt := uitest.Open(t, func() {
		Select("Letter", SelectOptions[string]{Items: []string{"a", "b", "c"}, Selected: &one})
	}, 300, 300)
	before := baseline()
	click(t, tt, "Letter")
	tt.Frame()
	cues(t, before, sound.Open)
	// Picking closes it too, so the leaving follows the choice.
	before = baseline()
	click(t, tt, "b")
	tt.Frame()
	if one != "b" {
		t.Fatalf("one %q", one)
	}
	cues(t, before, sound.Select, sound.Close)
	before = baseline()
	click(t, tt, "Letter")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	cues(t, before, sound.Open, sound.Close)
	// A frame with the panel already folded sounds no second leaving.
	before = baseline()
	tt.Frame()
	cues(t, before)
	quiet(t, tt)
}

// TestMultiDropdownCues checks a tick that leaves the panel up sounds a
// toggle only: the leaving chime waits for the fold, not for the choice.
func TestMultiDropdownCues(t *testing.T) {
	two := []string{"a"}
	tt := uitest.Open(t, func() {
		MultiDropdown("Tags", []string{"a", "b"}, &two)
	}, 300, 300)
	before := baseline()
	click(t, tt, "Tags")
	tt.Frame()
	cues(t, before, sound.Open)
	before = baseline()
	click(t, tt, "b")
	tt.Frame()
	if !slices.Contains(two, "b") {
		t.Fatalf("two %v", two)
	}
	cues(t, before, sound.Toggle)
	// The face is what folds the panel, so that press is the leaving.
	before = baseline()
	click(t, tt, "Tags")
	tt.Frame()
	cues(t, before, sound.Close)
	quiet(t, tt)
}

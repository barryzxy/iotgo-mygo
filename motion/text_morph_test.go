package motion

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTextMorph(t *testing.T) {
	text := "ab"
	tt := ui.NewTester(func(c *ui.Context) { TextMorph(c, text, TextMorphOptions{}) }, 300, 60)
	tt.Frame()
	if _, ok := tt.Find("a"); !ok {
		t.Fatal("first string never drawn")
	}
	// Swap to a disjoint string: the morph runs, old glyphs leave, new ones arrive.
	text = "cd"
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	if _, ok := tt.Find("a"); !ok {
		t.Error("old glyph vanished before its fade finished")
	}
	settles(t, tt, "morph")
	if _, ok := tt.Find("c"); !ok {
		t.Error("new glyph never arrived")
	}
	if _, ok := tt.Find("a"); ok {
		t.Error("old glyph outstayed the morph")
	}
}

func TestTextMorphSharedStays(t *testing.T) {
	text := "cat"
	tt := ui.NewTester(func(c *ui.Context) { TextMorph(c, text, TextMorphOptions{}) }, 300, 60)
	tt.Frame()
	text = "cot" // shares c and t with the previous string.
	tt.Frame()
	settles(t, tt, "shared morph")
	if _, ok := tt.Find("o"); !ok {
		t.Error("added glyph did not appear")
	}
	if _, ok := tt.Find("a"); ok {
		t.Error("dropped glyph did not leave")
	}
	if _, ok := tt.Find("c"); !ok {
		t.Error("shared glyph was dropped")
	}
}

func TestTextMorphReduceMotion(t *testing.T) {
	text := "ab"
	tt := ui.NewTester(func(c *ui.Context) { TextMorph(c, text, TextMorphOptions{}) }, 300, 60)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	text = "cd"
	tt.Frame()
	// With less motion the new string is shown at once, no leftovers.
	if _, ok := tt.Find("c"); !ok {
		t.Error("still mode did not show the new string")
	}
	if _, ok := tt.Find("a"); ok {
		t.Error("still mode kept an old glyph")
	}
	if tt.FramePending() {
		t.Error("still mode kept animating")
	}
}

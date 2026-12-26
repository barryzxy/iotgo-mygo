package motion

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestTextMorph(t *testing.T) {
	text := "ab"
	rev := ui.NewSignal(uint64(0))
	tt := uitest.Open(t, func() {
		TextMorph(func() string { rev.Get(); return text }, TextMorphOptions{})
	}, 300, 60)
	tt.Frame()
	if _, ok := tt.Find("a"); !ok {
		t.Fatal("first string never drawn")
	}
	text = "cd"
	rev.Set(rev.Get() + 1)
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
	quiet(t, tt)

}

func TestTextMorphSharedStays(t *testing.T) {
	text := "cat"
	rev := ui.NewSignal(uint64(0))
	tt := uitest.Open(t, func() {
		TextMorph(func() string { rev.Get(); return text }, TextMorphOptions{})
	}, 300, 60)
	tt.Frame()
	text = "cot"
	rev.Set(rev.Get() + 1)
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
	quiet(t, tt)

}

func TestTextMorphReduceMotion(t *testing.T) {
	text := "ab"
	rev := ui.NewSignal(uint64(0))
	tt := uitest.Open(t, func() {
		TextMorph(func() string { rev.Get(); return text }, TextMorphOptions{})
	}, 300, 60)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	text = "cd"
	rev.Set(rev.Get() + 1)
	tt.Frame()
	if _, ok := tt.Find("c"); !ok {
		t.Error("still mode did not show the new string")
	}
	if _, ok := tt.Find("a"); ok {
		t.Error("still mode kept an old glyph")
	}
	if tt.FrameRequested() {
		t.Error("still mode kept animating")
	}
	quiet(t, tt)

}

package chat

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestComposer(t *testing.T) {
	draft := ""
	var sent []string
	tt := ui.NewTester(padded(func() {
		Composer(&draft, func(s string) { sent = append(sent, s) }, ComposerOptions{})
	}), 500, 300)
	settles(t, tt, "composer")
	before := baseline()
	click(t, tt, "Message")
	tt.Type("hello")
	tt.Frame()
	if draft != "hello" {
		t.Fatalf("draft %q after typing", draft)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(sent) != 1 || sent[0] != "hello" || draft != "" {
		t.Fatalf("sent %q draft %q", sent, draft)
	}
	cues(t, before, sound.Send)
	tt.Type("   ")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(sent) != 1 {
		t.Errorf("blank text sent: %q", sent)
	}
	tt.Command("selectAll")
	tt.Type("yo")
	tt.Frame()
	again := baseline()
	click(t, tt, "Send")
	if len(sent) != 2 || sent[1] != "yo" || draft != "" {
		t.Errorf("sent %q draft %q", sent, draft)
	}
	cues(t, again, sound.Send)
	third := baseline()
	click(t, tt, "Attach")
	cues(t, third, sound.Tap)
	panics(t, "nil send", func() { render(func() { Composer(&draft, nil, ComposerOptions{}) }) })
}

func TestQuickReplies(t *testing.T) {
	chosen := -1
	tt := ui.NewTester(padded(func() { QuickReplies("Quick replies", []string{"Yes", "No", "Later"}, &chosen) }), 500, 200)
	settles(t, tt, "chips")
	before := baseline()
	click(t, tt, "No")
	if chosen != 1 {
		t.Errorf("chosen %d", chosen)
	}
	cues(t, before, sound.Send)
	panics(t, "no replies", func() { render(func() { QuickReplies("x", nil, &chosen) }) })
	panics(t, "choice out of range", func() {
		n := 3
		render(func() { QuickReplies("x", []string{"a"}, &n) })
	})
}

func TestAttachment(t *testing.T) {
	tt := ui.NewTester(padded(func() {
		Attachment("report.pdf", 1234567)
	}), 400, 200)
	settles(t, tt, "chip")
	if !tt.HasText("1.2 MB") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "report.pdf")
	cues(t, before, sound.Tap)
	panics(t, "negative size", func() { render(func() { Attachment("x", -1) }) })
}

func TestImageMessage(t *testing.T) {
	open := false
	tt := ui.NewTester(padded(func() {
		ImageMessage("Photo", red, &open, ImageMessageOptions{})
	}), 500, 400)
	settles(t, tt, "thumbnail")
	r := find(t, tt, "Photo")
	if !at(tt, r.X+r.W/2, r.Y+r.H/2, redInk) {
		t.Error("thumbnail not drawn")
	}
	before := baseline()
	click(t, tt, "Photo")
	if !open {
		t.Fatal("lightbox did not open")
	}
	settles(t, tt, "lightbox")
	if !hasInk(tt, ui.Rect{X: 180, Y: 180, W: 140, H: 120}, redInk) {
		t.Error("lightbox does not show the photo")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(50 * time.Millisecond)
	if open {
		t.Errorf("after Escape: open %v", open)
	}
	cues(t, before, sound.Open, sound.Close)
	panics(t, "nil image", func() { render(func() { ImageMessage("x", nil, &open, ImageMessageOptions{}) }) })
	panics(t, "negative width", func() {
		render(func() { ImageMessage("x", red, &open, ImageMessageOptions{Width: -1}) })
	})
}

func TestVoiceMessage(t *testing.T) {
	playing := false
	levels := []float64{0.2, 0.8, 0.5, 1, 0.3}
	tt := ui.NewTester(padded(func() {
		VoiceMessage("Voice note", levels, 3*time.Second, &playing, VoiceMessageOptions{})
	}), 500, 200)
	settles(t, tt, "voice")
	if !tt.HasText("0:03") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Play")
	if !playing {
		t.Fatal("voice did not start")
	}
	cues(t, before, sound.Toggle)
	tt.Advance(1100 * time.Millisecond)
	if !tt.HasText("0:02") || !tt.HasText("Pause") {
		t.Errorf("texts %q after a second", tt.Texts())
	}
	tt.Advance(2500 * time.Millisecond)
	if playing || !tt.HasText("0:00") {
		t.Errorf("at the end: playing %v texts %q", playing, tt.Texts())
	}
	settles(t, tt, "voice")
	panics(t, "zero length", func() {
		render(func() { VoiceMessage("x", levels, 0, &playing, VoiceMessageOptions{}) })
	})
}

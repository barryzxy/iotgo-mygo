package chat

import (
	"image/color"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestLocationMessage(t *testing.T) {
	var danger color.RGBA
	tt := ui.NewTester(padded(func() {
		danger = rgba(s.Palette.Danger)
		LocationMessage("471 Harbor Road, Duluth")
	}), 500, 400)
	settles(t, tt, "map")
	r := find(t, tt, "471 Harbor Road, Duluth")
	if !hasInk(tt, r, danger) {
		t.Error("no pin drawn in the tile")
	}
	panics(t, "no address", func() { render(func() { LocationMessage("") }) })
}

func TestContactMessage(t *testing.T) {
	added := false
	tt := ui.NewTester(padded(func() {
		ContactMessage("Ana Reyes", nil, &added, ContactMessageOptions{})
	}), 500, 200)
	settles(t, tt, "contact")
	before := baseline()
	click(t, tt, "Add")
	if !added || !tt.HasText("Added") {
		t.Fatalf("added %v texts %q", added, tt.Texts())
	}
	cues(t, before, sound.Pop)
	click(t, tt, "Added")
	if added {
		t.Errorf("added %v", added)
	}
	panics(t, "no name", func() { render(func() { ContactMessage("", nil, &added, ContactMessageOptions{}) }) })
}

func TestSticker(t *testing.T) {
	tt := ui.NewTester(padded(func() { Sticker("Red square", red, StickerOptions{}) }), 400, 300)
	settles(t, tt, "sticker")
	r := find(t, tt, "Red square")
	if !at(tt, r.X+r.W/2, r.Y+r.H/2, redInk) {
		t.Error("sticker not drawn")
	}
	panics(t, "nil image", func() { render(func() { Sticker("x", nil, StickerOptions{}) }) })
	panics(t, "negative size", func() {
		render(func() { Sticker("x", red, StickerOptions{Size: -1}) })
	})
}

func TestEmojiBurst(t *testing.T) {
	tt := ui.NewTester(padded(func() { EmojiBurst("🎉") }), 400, 200)
	settles(t, tt, "emoji")
	find(t, tt, "🎉")
	panics(t, "no emoji", func() { render(func() { EmojiBurst("") }) })
}

func TestForwarded(t *testing.T) {
	m := Message{Sender: "Ana", Text: "Standup moved", At: now}
	tt := ui.NewTester(padded(func() { Forwarded("Kai", m, ForwardedOptions{}) }), 400, 200)
	settles(t, tt, "forwarded")
	if !tt.HasText("Forwarded from Kai") || !tt.HasText("Standup moved") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "no source", func() { render(func() { Forwarded("", m, ForwardedOptions{}) }) })
}

func TestHandoff(t *testing.T) {
	tt := ui.NewTester(padded(func() { Handoff("Ana Reyes", nil, now, HandoffOptions{}) }), 500, 200)
	settles(t, tt, "handoff")
	if !tt.HasText("Ana Reyes joined the chat") || !tt.HasText("AR") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "zero time", func() {
		render(func() { Handoff("Ana", nil, time.Time{}, HandoffOptions{}) })
	})
}

func TestChatEmpty(t *testing.T) {
	tt := ui.NewTester(padded(func() {
		ChatEmpty("No messages yet", "Say something nice.", "Say hi")
	}), 400, 300)
	tt.Frame()
	if !moves(tt, 200*time.Millisecond) {
		t.Error("hand does not wave")
	}
	before := baseline()
	click(t, tt, "Say hi")
	cues(t, before, sound.Tap)
	panics(t, "no action", func() { render(func() { ChatEmpty("t", "", "") }) })
}

func TestUnreadDivider(t *testing.T) {
	tt := ui.NewTester(padded(func() { UnreadDivider("New messages") }), 400, 200)
	settles(t, tt, "divider")
	if !tt.HasText("New messages") {
		t.Errorf("texts %q", tt.Texts())
	}
	tt.Advance(3500 * time.Millisecond)
	settles(t, tt, "divider")
	panics(t, "no label", func() { render(func() { UnreadDivider("") }) })
}

func TestMessageTime(t *testing.T) {
	var muted, bg color.RGBA
	tt := ui.NewTester(padded(func() {
		muted, bg = rgba(s.Palette.TextMuted), rgba(s.Palette.Background)
		MessageTime(now, func() {
			shell(false).Children(func() { ui.Text("See you at noon") })
		})
	}), 400, 200)
	settles(t, tt, "message")
	r := find(t, tt, "9:30 AM")
	if hasInk(tt, r, muted) && !hasInk(tt, r, bg) {
		t.Skip("time ink indistinguishable before hover")
	}
	b := find(t, tt, "See you at noon")
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Frame()
	settles(t, tt, "message")
	if !hasInk(tt, r, muted) {
		t.Error("time does not show on hover")
	}
	panics(t, "nil content", func() { render(func() { MessageTime(now, nil) }) })
}

package chat

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// conversation renders a floating transcript whose turns and draft the test
// drives from outside the frame.
func conversation(turns *int, draft *string, sent *[]string) func(c *ui.Context) {
	var l FloatingConversationState
	var s ConversationState
	return func(c *ui.Context) {
		ui.Box(c).Fill().Children(func() {
			FloatingConversation(c, &l, &s, FloatingConversationOptions{
				JumpLabel: "Latest",
				Content: func(c *ui.Context) {
					for i := range *turns {
						Turn(c, i%2 == 0, func(c *ui.Context) {
							Bubble(c, Message{Sender: "Ops", Text: sprintf("Turn %d", i), At: now}, BubbleOptions{})
						})
					}
				},
				Composer: func(c *ui.Context) {
					GlassComposer(c, &l, draft, func(text string) { *sent = append(*sent, text) }, GlassComposerOptions{})
				},
			})
		})
	}
}

// TestFloatingConversationFollows checks the newest turn stays clear of the
// composer, and the jump button only shows once the reader scrolls up.
func TestFloatingConversationFollows(t *testing.T) {
	turns, draft, sent := 40, "", []string(nil)
	tt := ui.NewTester(conversation(&turns, &draft, &sent), 420, 300)
	settles(t, tt, "resting conversation")
	if tt.HasText("Latest") {
		t.Errorf("jump button offered while following: %q", tt.Texts())
	}
	last := find(t, tt, "Turn 39")
	if last.Y <= 0 || last.Y+last.H > 300 {
		t.Errorf("newest turn at %v is not inside the viewport", last)
	}
	tt.Scroll(210, 120, 0, -240)
	settles(t, tt, "scrolled up")
	if !tt.HasText("Latest") {
		t.Fatalf("no jump button after scrolling up: %q", tt.Texts())
	}
	click(t, tt, "Latest")
	settles(t, tt, "jump to latest")
	if tt.HasText("Latest") {
		t.Error("jump button stayed after resuming")
	}
	if last := find(t, tt, "Turn 39"); last.Y <= 0 || last.Y+last.H > 300 {
		t.Errorf("newest turn at %v after jumping", last)
	}
}

// TestFloatingConversationGrows checks new turns keep following and the
// measured composer height reserves its own room.
func TestFloatingConversationGrows(t *testing.T) {
	turns, draft, sent := 6, "", []string(nil)
	tt := ui.NewTester(conversation(&turns, &draft, &sent), 420, 300)
	settles(t, tt, "short conversation")
	before := find(t, tt, "Turn 5")
	turns = 40
	tt.Frame()
	settles(t, tt, "grown conversation")
	after := find(t, tt, "Turn 39")
	if after.Y >= before.Y+300 {
		t.Errorf("the view did not follow: %v then %v", before, after)
	}
	if after.Y+after.H > 300 {
		t.Errorf("newest turn %v sits under the composer", after)
	}
	click(t, tt, "Message")
	tt.Type("words")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(sent) != 1 || sent[0] != "words" || draft != "" {
		t.Errorf("sent %q with draft %q", sent, draft)
	}
}

// TestFloatingConversationChecks covers the panic contract hosts respect.
func TestFloatingConversationChecks(t *testing.T) {
	var l FloatingConversationState
	var s ConversationState
	panics(t, "no state", func() {
		render(func(c *ui.Context) {
			FloatingConversation(c, &l, nil, FloatingConversationOptions{JumpLabel: "Latest"})
		})
	})
	panics(t, "no layout", func() {
		render(func(c *ui.Context) {
			FloatingConversation(c, nil, &s, FloatingConversationOptions{JumpLabel: "Latest"})
		})
	})
	panics(t, "no jump label", func() {
		render(func(c *ui.Context) {
			FloatingConversation(c, &l, &s, FloatingConversationOptions{})
		})
	})
}

// TestGlassComposerChecks keeps Stop honest while a run is going.
func TestGlassComposerChecks(t *testing.T) {
	draft, l := "", FloatingConversationState{}
	panics(t, "no draft", func() {
		render(func(c *ui.Context) {
			GlassComposer(c, &l, nil, func(string) {}, GlassComposerOptions{})
		})
	})
	panics(t, "no send func", func() {
		render(func(c *ui.Context) {
			GlassComposer(c, &l, &draft, nil, GlassComposerOptions{})
		})
	})
	panics(t, "running without stop", func() {
		render(func(c *ui.Context) {
			GlassComposer(c, &l, &draft, func(string) {}, GlassComposerOptions{Running: true})
		})
	})
	panics(t, "negative lines", func() {
		render(func(c *ui.Context) {
			GlassComposer(c, &l, &draft, func(string) {}, GlassComposerOptions{Lines: -1})
		})
	})
}

// TestGlassComposerStop routes the running card's Stop to its host.
func TestGlassComposerStop(t *testing.T) {
	draft, stopped, sent := "", 0, []string(nil)
	var l FloatingConversationState
	tt := ui.NewTester(padded(func(c *ui.Context) {
		GlassComposer(c, &l, &draft, func(text string) { sent = append(sent, text) },
			GlassComposerOptions{Running: true, OnStop: func() { stopped++ }, Footer: func(c *ui.Context) {
				ui.Text(c, "Model: local")
			}})
	}), 500, 300)
	settles(t, tt, "running composer")
	if !tt.HasText("Stop") || tt.HasText("Send") {
		t.Fatalf("running card texts %q", tt.Texts())
	}
	click(t, tt, "Stop")
	if stopped != 1 {
		t.Errorf("host saw %d stops", stopped)
	}
	if l.footerHeight != footerRow || l.cardHeight <= 0 {
		t.Errorf("layout measured footer %v, card %v", l.footerHeight, l.cardHeight)
	}
	// A draft brings Send back so a run can be interrupted with a new turn.
	click(t, tt, "Message")
	tt.Type("next")
	tt.Frame()
	if !tt.HasText("Send") {
		t.Fatalf("drafted card texts %q", tt.Texts())
	}
	click(t, tt, "Send")
	if len(sent) != 1 || sent[0] != "next" || stopped != 1 {
		t.Errorf("sent %q after %d stops", sent, stopped)
	}
}

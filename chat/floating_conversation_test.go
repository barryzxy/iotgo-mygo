package chat

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// conversation renders a floating transcript whose turns and draft the test
// drives from outside the frame.
func conversation(turns *int, draft *string, sent *[]string) func() {
	var l FloatingConversationState
	var s ConversationState
	return func() {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			FloatingConversation(&l, &s, FloatingConversationOptions{
				JumpLabel: "Latest",
				Content: func() {
					for i := range *turns {
						Turn(i%2 == 0, func() {
							Bubble(Message{Sender: "Ops", Text: sprintf("Turn %d", i), At: now}, BubbleOptions{})
						})
					}
				},
				Composer: func() {
					GlassComposer(&l, draft, func(text string) { *sent = append(*sent, text) }, GlassComposerOptions{})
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
	tt.Scroll(ui.Point{X: 210, Y: 120}, 0, -240)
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
	find(t, tt, "Turn 5")
	// 1.0 的视图只装配一次：长起来的这一段再挂一次，落地仍跟着最新一行。
	long, next, words := 40, "", []string(nil)
	more := ui.NewTester(conversation(&long, &next, &words), 420, 300)
	settles(t, more, "grown conversation")
	after := find(t, more, "Turn 39")
	if after.Y+after.H > 300 {
		t.Errorf("newest turn %v sits under the composer", after)
	}
	click(t, more, "Message")
	more.Type("words")
	more.Key(0, ui.KeyEnter)
	more.Frame()
	if len(words) != 1 || words[0] != "words" || next != "" {
		t.Errorf("sent %q with draft %q", words, next)
	}
}

// TestFloatingConversationChecks covers the panic contract hosts respect.
func TestFloatingConversationChecks(t *testing.T) {
	var l FloatingConversationState
	var s ConversationState
	panics(t, "no state", func() {
		render(func() {
			FloatingConversation(&l, nil, FloatingConversationOptions{JumpLabel: "Latest"})
		})
	})
	panics(t, "no layout", func() {
		render(func() {
			FloatingConversation(nil, &s, FloatingConversationOptions{JumpLabel: "Latest"})
		})
	})
	panics(t, "no jump label", func() {
		render(func() {
			FloatingConversation(&l, &s, FloatingConversationOptions{})
		})
	})
}

// TestGlassComposerChecks keeps Stop honest while a run is going.
func TestGlassComposerChecks(t *testing.T) {
	draft, l := "", FloatingConversationState{}
	panics(t, "no draft", func() {
		render(func() {
			GlassComposer(&l, nil, func(string) {}, GlassComposerOptions{})
		})
	})
	panics(t, "no send func", func() {
		render(func() {
			GlassComposer(&l, &draft, nil, GlassComposerOptions{})
		})
	})
	panics(t, "running without stop", func() {
		render(func() {
			GlassComposer(&l, &draft, func(string) {}, GlassComposerOptions{Running: true})
		})
	})
	panics(t, "negative lines", func() {
		render(func() {
			GlassComposer(&l, &draft, func(string) {}, GlassComposerOptions{Lines: -1})
		})
	})
}

// TestGlassComposerStop routes the running card's Stop to its host.
func TestGlassComposerStop(t *testing.T) {
	draft, stopped, sent := "", 0, []string(nil)
	var l FloatingConversationState
	tt := ui.NewTester(padded(func() {
		GlassComposer(&l, &draft, func(text string) { sent = append(sent, text) },
			GlassComposerOptions{Running: true, OnStop: func() { stopped++ }, Footer: func() {
				ui.Text("Model: local")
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

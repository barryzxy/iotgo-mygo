package chat

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// ConversationState holds one transcript's scroll and following. Keep it beside
// the app data; replacing the transcript replaces this state.
type ConversationState struct {
	// Scroll is where the transcript stands; hosts may read or set it. Leave it
	// nil and the first FloatingConversation makes one.
	Scroll *ui.ScrollState
	paused bool
	pauseY float32
}

// scroll makes the transcript's scroll state on first use.
func (s *ConversationState) scroll() *ui.ScrollState {
	if s.Scroll == nil {
		s.Scroll = ui.NewScrollState()
	}
	return s.Scroll
}

// AtLatest reports whether the last laid out viewport sits at its end.
func (s *ConversationState) AtLatest() bool {
	if s.Scroll == nil {
		return true
	}
	return s.Scroll.Y() >= s.Scroll.MaxY()-2
}

// JumpToLatest resumes following the newest turn.
func (s *ConversationState) JumpToLatest() {
	s.paused = false
	s.scroll().ScrollTo(0, math.MaxFloat32)
}

// PauseFollowing stops snapping for this frame, keeping the place the reader
// reached. A turn that grows while being built calls it.
func (s *ConversationState) PauseFollowing(y float32) {
	s.paused, s.pauseY = true, y
}

// resume drops a stale pause once the reader is back at the end.
func (s *ConversationState) resume() {
	if s.paused && s.Scroll != nil && s.Scroll.Y() != s.pauseY && s.AtLatest() {
		s.paused = false
	}
}

// FloatingConversationState carries the measurements a floating composer and
// its conversation share. Keep one beside each ConversationState and hand it
// to both builders.
type FloatingConversationState struct {
	height       float32
	cardHeight   float32
	footerHeight float32
}

// Resting heights used until a composer measures itself.
const (
	restingComposer = 140
	restingCard     = 96
	footerRow       = 28
	edgeBlurFade    = 24
)

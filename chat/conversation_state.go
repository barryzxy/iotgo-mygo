package chat

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// ConversationState holds one transcript's scroll and following. Keep it beside
// the app data; replacing the transcript replaces this state.
type ConversationState struct {
	// Scroll is where the transcript stands; hosts may read or set it.
	Scroll ui.ScrollState
	paused bool
	pauseY float32
}

// AtLatest reports whether the last laid out viewport sits at its end.
func (s *ConversationState) AtLatest() bool { return s.Scroll.Y >= s.Scroll.MaxY-2 }

// JumpToLatest resumes following the newest turn on the next build.
func (s *ConversationState) JumpToLatest() {
	s.paused = false
	s.Scroll.Y = math.MaxFloat32
}

// PauseFollowing stops snapping for this frame, keeping the place the reader
// reached. A turn that grows while being built calls it.
func (s *ConversationState) PauseFollowing(y float32) {
	s.paused, s.pauseY = true, y
}

// resume drops a stale pause once the reader is back at the end.
func (s *ConversationState) resume() {
	if s.paused && s.Scroll.Y != s.pauseY && s.AtLatest() {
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

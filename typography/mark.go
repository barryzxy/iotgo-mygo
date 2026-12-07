package typography

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Mark fades in a search-match highlight.
func Mark(text string) ui.Element {
	e := ui.Text(text)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	p := e.Keyframes("mark", []ui.Keyframe{{Value: 0}, {At: 160 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	// TODO(mygo 1.0): .TextBackground is an attribute now: put s.TextBackground(…) in the element's Style, given a signal or a function of the state
	return e.Style(s.TextBackground(s.Palette.Warning.Alpha(0.35 * p)))
}

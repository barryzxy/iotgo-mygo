package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
)

var refade = replay(200*time.Millisecond, ui.EaseOut)

// FadeIn fades content in when built and when run changes.
func FadeIn(run uint64, content func()) ui.Element {
	if content == nil {
		panic("motion: FadeIn needs content")
	}
	root := ui.Box()
	// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	return root.Style(ui.LiveOpacity(root.Keyframes("crychic.in", refade, ui.KeyframeOptions{Run: run}))).Children(content)
}

package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
)

var breathe = []ui.Keyframe{{Value: 1}, {At: 1600 * time.Millisecond, Value: 0.45, Ease: ui.EaseInOut},
	{At: 3200 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}}

// Breathe pulses the opacity of content in a loop.
func Breathe(content func()) ui.Element {
	if content == nil {
		panic("motion: Breathe needs content")
	}
	root := ui.Box()
	// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	return root.Style(ui.LiveOpacity(root.Keyframes("crychic.breathe", breathe, forever))).Children(content)
}

package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
)

var beat = []ui.Keyframe{{Value: 1}, {At: 140 * time.Millisecond, Value: 1.15, Ease: ui.EaseOut},
	{At: 280 * time.Millisecond, Value: 1, Ease: ui.EaseIn}, {At: 420 * time.Millisecond, Value: 1.1, Ease: ui.EaseOut},
	{At: 560 * time.Millisecond, Value: 1, Ease: ui.EaseIn}, {At: 1200 * time.Millisecond, Value: 1}}

// Beat scales content like a heartbeat in a loop.
func Beat(content func()) ui.Element {
	if content == nil {
		panic("motion: Beat needs content")
	}
	root := ui.Box()
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	s := root.Keyframes("crychic.beat", beat, forever)
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	return root.Scale(s, s).Children(content)
}

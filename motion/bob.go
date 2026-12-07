package motion

import (
	s "github.com/egoist/mygo/style"

	"time"

	"github.com/egoist/mygo/ui"
)

var bob = []ui.Keyframe{{Value: 0}, {At: 1200 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
	{At: 2400 * time.Millisecond, Value: 0, Ease: ui.EaseInOut}}

// Bob floats content up and down in a loop.
func Bob(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: Bob needs content")
	}
	root := ui.Box()
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	return root.Style(s.Translate(0, -c.Theme().Space(1.5)*root.Keyframes("crychic.bob", bob, forever))).Children(content)
}

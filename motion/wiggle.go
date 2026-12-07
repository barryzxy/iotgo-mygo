package motion

import (
	s "github.com/egoist/mygo/style"

	"time"

	"github.com/egoist/mygo/ui"
)

var wiggle = []ui.Keyframe{{Value: 0}, {At: 80 * time.Millisecond, Value: -6}, {At: 160 * time.Millisecond, Value: 6},
	{At: 240 * time.Millisecond, Value: -4}, {At: 320 * time.Millisecond, Value: 4}, {At: 400 * time.Millisecond, Value: 0}}

// Wiggle rocks content a few degrees each time run changes.
func Wiggle(run uint64, content func()) ui.Element {
	if content == nil {
		panic("motion: Wiggle needs content")
	}
	root := ui.Box()
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	return root.Style(s.Rotate(onChange(root, run, wiggle))).Children(content)
}

package motion

import (
	s "github.com/egoist/mygo/style"

	"time"

	"github.com/egoist/mygo/ui"
)

// Shake shakes content sideways each time run changes.
func Shake(run uint64, content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: Shake needs content")
	}
	d := c.Theme().Space(1.5)
	ms := time.Millisecond
	root := ui.Box()
	x := onChange(root, run, []ui.Keyframe{{Value: 0}, {At: 60 * ms, Value: -d}, {At: 120 * ms, Value: d},
		{At: 180 * ms, Value: -0.6 * d}, {At: 240 * ms, Value: 0.6 * d}, {At: 300 * ms, Value: 0}})
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	return root.Style(s.Translate(x, 0)).Children(content)
}

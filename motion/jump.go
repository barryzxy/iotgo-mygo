package motion

import (
	s "github.com/egoist/mygo/style"

	"time"

	"github.com/egoist/mygo/ui"
)

// Jump bounces content once each time run changes.
func Jump(run uint64, content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: Jump needs content")
	}
	t := c.Theme()
	ms := time.Millisecond
	root := ui.Box()
	y := onChange(root, run, []ui.Keyframe{{Value: 0}, {At: 160 * ms, Value: -t.Space(3), Ease: ui.EaseOut},
		{At: 320 * ms, Value: 0, Ease: ui.EaseIn}, {At: 400 * ms, Value: -t.Space(1), Ease: ui.EaseOut},
		{At: 480 * ms, Value: 0, Ease: ui.EaseIn}})
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	return root.Style(s.Translate(0, y)).Children(content)
}

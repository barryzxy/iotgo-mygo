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
	y := loopAnim(bob)
	root := ui.Box()
	return root.Style(s.Y(func() float32 { return -c.Theme().Space(1.5) * y.Get() })).Children(content)
}

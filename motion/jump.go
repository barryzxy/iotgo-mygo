package motion

import (
	s "github.com/egoist/mygo/style"
	"time"

	"github.com/egoist/mygo/ui"
)

// Jump bounces content once each time run changes.
func Jump(run *ui.Signal[uint64], content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: Jump needs content")
	}
	t := ui.Untrack(c.Theme)
	ms := time.Millisecond
	root := ui.Box()
	y := onChange(run, []ui.Keyframe{{Value: 0}, {At: 160 * ms, Value: -t.Space(3), Ease: ui.EaseOut},
		{At: 320 * ms, Value: 0, Ease: ui.EaseIn}, {At: 400 * ms, Value: -t.Space(1), Ease: ui.EaseOut},
		{At: 480 * ms, Value: 0, Ease: ui.EaseIn}})
	return root.Style(s.Y(y)).Children(content)
}

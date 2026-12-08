package motion

import (
	s "github.com/egoist/mygo/style"
	"time"

	"github.com/egoist/mygo/ui"
)

// Shake shakes content sideways each time run changes.
func Shake(run *ui.Signal[uint64], content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: Shake needs content")
	}
	d := ui.Untrack(c.Theme).Space(1.5)
	ms := time.Millisecond
	x := onChange(run, []ui.Keyframe{{Value: 0}, {At: 60 * ms, Value: -d}, {At: 120 * ms, Value: d},
		{At: 180 * ms, Value: -0.6 * d}, {At: 240 * ms, Value: 0.6 * d}, {At: 300 * ms, Value: 0}})
	root := ui.Box()
	return root.Style(s.X(x)).Children(content)
}

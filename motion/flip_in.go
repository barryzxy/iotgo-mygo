package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlipIn turns content in about its top edge.
func FlipIn(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: FlipIn needs content")
	}
	k := enterOnce()
	root := ui.Box()
	sy := func() float32 { return max(k.Get(), 0.001) }
	return root.Style(s.Origin(0.5, 0), s.Perspective(ui.Untrack(c.Theme).Space(200)), s.RotateX(func() float32 { return -90 * (1 - k.Get()) }), s.ScaleY(sy), ui.LiveOpacity(k.Get)).Children(content)
}

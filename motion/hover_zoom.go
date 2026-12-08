package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HoverZoom scales content inside a clip while hovered.
func HoverZoom(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: HoverZoom needs content")
	}
	hot := ui.NewSignal(false)
	root := ui.Box().Style(s.Overflow(s.Clip), s.Radius(ui.Untrack(c.Theme).Radius))
	root.OnHover(func(in bool) { hot.Set(in) })
	scale := ui.AnimateTo(func() float32 {
		if hot.Get() {
			return 1.06
		}
		return 1
	}, ui.Smooth)
	return root.Children(func() {
		ui.Box().Style(s.ScaleX(scale.Get), s.ScaleY(scale.Get)).Children(content)
	})
}

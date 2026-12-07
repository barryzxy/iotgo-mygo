package layout

import (
	s "github.com/egoist/mygo/style"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// Reveal rises and fades content in once it shows.
func Reveal(content func()) ui.Element {
	root := ui.Box()
	shown := ui.NewSignal(false)
	in := root.InView(ui.InViewOptions{})
	ui.Watch(in.Get, func(visible, _ bool) {
		if visible {
			shown.Set(true)
		}
	})
	if !shown.Peek() {
		// Whether the content has risen yet is settled as the view is made: a
		// view runs once, and this read is on purpose rather than by mistake.
		kit.Settle(root, []float32{0}, func() []float32 { return []float32{unit(in.Peek())} })
	}
	return root.Children(func() {
		b := ui.Box()
		h := ui.AnimateTo(func() float32 { return unit(!shown.Get()) }, ui.Smooth)
		// The rise is bound rather than read: the height of a fade is the one
		// thing that has to keep up with the tween.
		b.Style(s.X(0), s.Y(func() float32 { return 12 * h.Get() })).
			Style(ui.LiveOpacity(func() float32 { return 1 - h.Get() })).Children(content)
	})
}

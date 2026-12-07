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
	if !shown.Get() {
		kit.Settle(root, []float32{0}, func() []float32 { return []float32{unit(in.Get())} })
	}
	return root.Children(func() {
		b := ui.Box()
		h := ui.AnimateTo(func() float32 { return unit(!shown.Get()) }, ui.Smooth)
		b.Style(s.Translate(0, 12*h.Get())).Style(ui.LiveOpacity(1 - h.Get())).Children(content)
	})
}
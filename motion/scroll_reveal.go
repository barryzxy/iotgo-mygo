package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollReveal raises each row in as it first shows.
func ScrollReveal(n int, row func(i int)) ui.Element {
	if n < 0 || row == nil {
		panic("motion: ScrollReveal needs n ≥ 0 and a row")
	}
	t := ui.Untrack(ui.Current().Theme)
	return ui.Column().Style(s.Gap(t.Space(2))).Children(func() {
		for i := range n {
			idx := i
			w := ui.Box().Key(idx)
			in := w.InView(ui.InViewOptions{})
			seen := ui.NewSignal(false)
			ui.Watch(in.Get, func(v, _ bool) {
				if v {
					seen.Set(true)
				}
			})
			if !seen.Peek() {
				kit.Settle(w, []float32{0}, func() []float32 { return []float32{unit(in.Get())} })
			}
			k := ui.AnimateTo(func() float32 { return unit(seen.Get()) }, ui.Smooth)
			w.Children(func() {
				ui.Box().Style(s.Opacity(k.Get), s.Y(func() float32 { return (1 - k.Get()) * t.Space(4) })).Children(func() { row(idx) })
			})
		}
	})
}

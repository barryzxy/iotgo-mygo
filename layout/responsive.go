package layout

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Responsive rows items at minWidth or wider, else stacks them.
func Responsive(minWidth float32, items []func()) ui.Element {
	c := ui.Current()
	if !finite(minWidth) || minWidth <= 0 {
		panic("layout: Responsive minWidth must be finite and positive")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Width(s.Fill))
	w := ui.NewSignal(float32(0))
	// Both reads are Settle's own, made as the element paints: the width that
	// decides the layout is followed by the binding further down.
	kit.Settle(root, []float32{w.Peek()}, func() []float32 {
		w.Set(root.LayoutBounds().W)
		return []float32{w.Peek()}
	})
	wideItems := func(row bool) {
		for i, it := range items {
			b := ui.Column().Key(i).Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true, Size: true}))
			if row {
				b.Style(s.Grow(1), s.Basis(0))
			}
			b.Children(it)
		}
	}
	return root.Children(func() {
		ui.DynamicOn(func() bool { return w.Get() >= minWidth }, func(wide bool) {
			gap := t.Space(3)
			if wide {
				ui.Row().Key("wide").Style(s.Width(s.Fill), s.Gap(gap), s.Align(s.Start)).Children(func() { wideItems(true) })
				return
			}
			ui.Column().Key("narrow").Style(s.Width(s.Fill), s.Gap(gap)).Children(func() { wideItems(false) })
		})
	})
}

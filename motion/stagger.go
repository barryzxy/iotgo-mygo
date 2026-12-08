package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StaggerOptions tune a Stagger.
type StaggerOptions struct {
	Step time.Duration
}

// Stagger builds n items, each arriving a step later.
func Stagger(n int, item func(i int), o StaggerOptions) ui.Element {
	if n < 0 || item == nil || o.Step < 0 {
		panic("motion: Stagger needs n ≥ 0, an item and a positive Step")
	}
	if o.Step == 0 {
		o.Step = 40 * time.Millisecond
	}
	t := ui.Untrack(ui.Current().Theme)
	root := ui.Column().Style(s.Gap(t.Space(2)))
	return root.Children(func() {
		for i := range n {
			idx := i
			delay := time.Duration(idx) * o.Step
			k := ui.Keyframes(arrive, ui.KeyframeOptions{Delay: delay})
			ui.Box().Key(idx).Style(ui.LiveOpacity(k.Get), s.Y(func() float32 { return (1 - k.Get()) * t.Space(2) })).Children(func() { item(idx) })
		}
	})
}

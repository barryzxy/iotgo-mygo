package layout

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AutoGrid fits as many columns as minWidth allows.
func AutoGrid(minWidth float32, items []func()) ui.Element {
	c := ui.Current()
	if !finite(minWidth) || minWidth <= 0 {
		panic("layout: AutoGrid minWidth must be finite and positive")
	}
	gap := c.Theme().Space(3)
	// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Width(s.Fill), s.Gap(gap))
	w := root.LayoutBounds().W
	kit.Settle(root, []float32{w}, func() []float32 { return []float32{root.LayoutBounds().W} })
	// TODO(mygo 1.0): .Columns is an attribute now: put s.Columns(…) in the element's Style, given a signal or a function of the state
	return root.Columns(max(1, int((w+gap)/(minWidth+gap)))).Children(func() {
		for i, it := range items {
			ui.Box().Key(i).Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true, Size: true})).Children(it)
		}
	})
}

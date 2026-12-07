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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	w := root.LayoutBounds().W
	kit.Settle(root, []float32{w}, func() []float32 { return []float32{root.LayoutBounds().W} })
	wide := w >= minWidth
	if wide {
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Row is an attribute now: put s.Row(…) in the element's Style, given a signal or a function of the state
		root.Style(s.Direction(s.Horizontal)).Style(s.Align(s.Start))
	}
	return root.Children(func() {
		for i, it := range items {
			b := ui.Column().Key(i).Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true, Size: true}))
			if wide {
				// TODO(mygo 1.0): .Basis is an attribute now: put s.Basis(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
				b.Style(s.Grow(1)).Style(s.Basis(0))
			}
			b.Children(it)
		}
	})
}

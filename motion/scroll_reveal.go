package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollReveal raises each row in as it first shows.
func ScrollReveal(n int, row func(i int)) ui.Element {
	c := ui.Current()
	if n < 0 || row == nil {
		panic("motion: ScrollReveal needs n ≥ 0 and a row")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(s.Gap(t.Space(2))).Children(func() {
		for i := range n {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			w := ui.Box()
			// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
			seen := ui.Local(w, "seen", func() bool { return false })
			// TODO(mygo 1.0): .InView takes ui.InViewOptions{Amount, Margin} and returns a ui.Reader[bool] in 1.0: read it with Get in a binding
			if w.InView() {
				*seen = true
			}
			if !*seen {
				kit.Settle(w, []float32{0}, func() []float32 {
					// TODO(mygo 1.0): .InView takes ui.InViewOptions{Amount, Margin} and returns a ui.Reader[bool] in 1.0: read it with Get in a binding
					return []float32{unit(w.InView())}
				})
			}
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			k := w.AnimateTo("in", unit(*seen), ui.Smooth)
			w.Children(func() {
				// TODO(mygo 1.0): .Opacity(k) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				ui.Box().Style(s.Opacity(k)).Translate(0, (1-k)*t.Space(4)).Children(func() { row(i) })
			})
		}
	})
}

package typography

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LoadingDots cycles three dots beside a label.
func LoadingDots(label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(0.5)))
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
	phase := root.Loop("dots", 900*time.Millisecond, ui.Linear)
	active := int(phase*3) % 3
	return root.Children(func() {
		ui.Text(label)
		for i := range 3 {
			dot := ui.Text(".")
			target := float32(0.25)
			if i == active {
				target = 1
			}
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			dot.Style(ui.LiveOpacity(dot.AnimateTo("alpha", target, ui.Snappy)))
		}
	})
}

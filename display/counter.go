package display

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Counter is a big number counting toward its target.
func Counter(target int) ui.Element {
	c := ui.Current()
	if target < 0 {
		panic("display: Counter target must be non-negative")
	}
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	current := ui.Local(root, "current", func() int { return 0 })
	targetValue := ui.Local(root, "target", func() int { return target })
	started := ui.Local(root, "started", func() bool { return false })
	if !*started {
		*started = true
		// TODO(mygo 1.0): animations keyed on an element are gone: Jump, Velocity and Settled are methods of the *ui.Animated made once (see docs/ui/migration.md#animation)
		root.Jump("count", 0)
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	p := root.AnimateTo("count", 1, ui.Smooth)
	shown := *current + int(math.Round(float64(*targetValue-*current)*float64(p)))
	if *targetValue != target {
		*current = shown
		*targetValue = target
		root.Jump("count", 0)
		p = root.AnimateTo("count", 1, ui.Smooth)
	}
	shown = *current + int(math.Round(float64(*targetValue-*current)*float64(p)))
	if p == 1 {
		shown = *targetValue
		*current = *targetValue
	}
	return root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(strconv.Itoa(shown)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(2)), s.FontFeatures("tnum"))
	})
}

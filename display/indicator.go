package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Indicator is a colored dot animating to new states.
)

func Indicator(color s.Color) ui.Element {
	c := ui.Current()
	dot := ui.Box().Style(s.AlignSelf(s.Start), s.Radius(999)).Style(s.Width(c.Theme().Space(2.5)), s.Height(c.Theme().Space(2.5)))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	return dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return color }, ui.Snappy).Get))
}

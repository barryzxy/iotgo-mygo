package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Indicator is a colored dot animating to new states.
)

func Indicator(color s.Color) ui.Element {
	c := ui.Current()
	dot := ui.Box().Style(s.AlignSelf(s.Start), s.Radius(999)).Style(s.Width(ui.Untrack(c.Theme).Space(2.5)), s.Height(ui.Untrack(c.Theme).Space(2.5)))
	return dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return color }, ui.Snappy).Get))
}

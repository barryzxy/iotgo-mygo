package motion

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RollingDigits shows value in large digits that roll on change.
func RollingDigits(value int64) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .FontSize(t.Rem(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.FontSize(t.Rem(2)), s.FontWeight(s.Bold))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	prev := ui.Local(root, "prev", func() int64 { return value })
	down := ui.Local(root, "down", func() bool { return false })
	if value != *prev {
		*down, *prev = value < *prev, value
	}
	return root.Children(func() {
		ui.Text(strconv.FormatInt(value, 10)).Style(s.FontFeatures("tnum")).ContentTransition(ui.ContentTransition{Numeric: true, Down: *down})
	})
}

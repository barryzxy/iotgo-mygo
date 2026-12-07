package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Skeleton is a placeholder block with a moving sheen.
)

func Skeleton() ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return sheen(ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(4))), t.Radius)
}

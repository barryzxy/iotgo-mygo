package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// SkeletonText is n sheen lines, the last one shorter.
)

func SkeletonText(lines int) ui.Element {
	c := ui.Current()
	if lines < 1 {
		panic("feedback: SkeletonText needs a line")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleNone)
	return root.Children(func() {
		for i := range lines {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Height(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			line := ui.Box().Style(s.Height(t.Space(3)), s.Width(s.Percent(100)))
			if i == lines-1 && lines > 1 {
				// TODO(mygo 1.0): .WidthPercent is an attribute now: put s.WidthPercent(…) in the element's Style, given a signal or a function of the state
				line.WidthPercent(60)
			}
			sheen(line, t.Space(1.5))
		}
	})
}

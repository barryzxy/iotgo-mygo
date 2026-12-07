package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// SkeletonList is rows of a sheen avatar and two lines.
)

func SkeletonList(rows int) ui.Element {
	c := ui.Current()
	if rows < 1 {
		panic("feedback: SkeletonList needs a row")
	}
	t := c.Theme()
	d := t.Space(10)
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Role(ui.RoleNone)
	return root.Children(func() {
		for i := range rows {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
				sheen(ui.Box().Size(d, d).Style(s.NoShrink(true)), d/2)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.Gap(t.Space(2))).Children(func() {
					// TODO(mygo 1.0): .Height(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					sheen(ui.Box().Style(s.Width(s.Percent(40)), s.Height(t.Space(3))), t.Space(1.5))
					// TODO(mygo 1.0): .Height(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					sheen(ui.Box().Style(s.Width(s.Percent(80)), s.Height(t.Space(3))), t.Space(1.5))
				})
			})
		}
	})
}

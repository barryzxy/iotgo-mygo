package navigation

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// SideNav is a column of destinations; the highlight slides.
)

func SideNav(label string, list []NavItem, active *int) ui.Element {
	c := ui.Current()
	items("SideNav", label, list, active)
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(56)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(t.Space(56)), s.Gap(t.Space(0.5)), s.Padding(t.Space(2))).FocusGroup(ui.Vertical).Label(label)
	id := root.ID()
	root.Children(func() {
		if navList("SideNav", id, list, active, 0) {
			root.SetChanged()
		}
	})
	return root
}

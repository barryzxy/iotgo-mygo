package navigation

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SideNav is a column of destinations; the highlight slides.
func SideNav(label string, list []NavItem, active *int) ui.Element {
	items("SideNav", label, list, active)
	t := ui.Untrack(ui.Current().Theme)
	root := ui.Column().Style(s.Width(t.Space(56)), s.Gap(t.Space(0.5)), s.Padding(t.Space(2))).FocusGroup(ui.Vertical).Label(label)
	id := root.ID()
	root.Children(func() { navList("SideNav", id, list, active, func() float32 { return 0 }) })
	return root
}

package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DockBar is a bottom dock whose icons magnify by pointer.
func DockBar(label string, apps []NavItem, opened *int) ui.Element {
	c := ui.Current()
	if label == "" || len(apps) == 0 || opened == nil || *opened < -1 || *opened >= len(apps) {
		panic(fmt.Sprintf("navigation: DockBar %q needs apps and an opened app or -1", label))
	}
	t := c.Theme()
	items := make([]motion.MagnifyItem, len(apps))
	for i, a := range apps {
		items[i] = motion.MagnifyItem{Icon: a.Icon, Label: a.Label}
	}
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(t.Space(2))).FocusGroup(ui.Horizontal).Label(label)
	return root.Children(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		motion.Magnify(items, opened, motion.MagnifyOptions{Indicator: true}).OnChange(func() {
			root.SetChanged()
			kit.Log("DockBar", "opened", "index", *opened)
		})
	})
}

package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SectionSwitch is segments over sections; the section slides.
func SectionSwitch(label string, names []string, active *int, section func(i int)) ui.Element {
	c := ui.Current()
	if section == nil {
		panic(fmt.Sprintf("navigation: SectionSwitch %q needs sections", label))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Gap(t.Space(3)), s.Align(s.Stretch))
	return root.Children(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		choice.Segments(label, names, active).OnChange(func() {
			root.SetChanged()
			kit.Log("SectionSwitch", "switched", "index", *active)
		})
		kit.Slide(*active, func() { section(*active) })
	})
}

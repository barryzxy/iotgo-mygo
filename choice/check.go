package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Check is a check box whose mark draws in.
func Check(label string, checked *bool) ui.Element {
	c := ui.Current()
	if checked == nil || label == "" {
		panic("choice: " + who("Check", label) + " needs a label and state")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.CheckboxBase(checked).Label(label).Style(s.Gap(t.Space(2)))
	on := *checked
	root.Children(func() {
		box(root, on, false)
		ui.Text(label)
	})
	kit.Change(root, sound.Toggle, func() {
		kit.Log("Check", "toggled", "on", *checked)
	})
	return root
}

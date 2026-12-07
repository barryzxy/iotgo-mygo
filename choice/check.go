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
	state := ptrBool(checked)
	root := ui.CheckboxBase(state).Label(label).Style(s.Gap(t.Space(2)))
	root.Children(func() {
		box(state.Get, func() bool { return false })
		ui.Text(label)
	})
	kit.Change(root, sound.Toggle, func() {
		kit.Log("Check", "toggled", "on", state.Get())
	})
	return root
}

package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Switch is a pill toggle whose knob springs.
func Switch(label string, on *bool) ui.Element {
	c := ui.Current()
	if on == nil || label == "" {
		panic("choice: " + who("Switch", label) + " needs a label and state")
	}
	t := ui.Untrack(c.Theme)
	state := ptrBool(on)
	root := ui.SwitchBase(state).Label(label).Style(s.Gap(t.Space(2)))
	root.Children(func() {
		track(state.Get)
		ui.Text(label)
	})
	kit.Change(root, sound.Toggle, func() {
		kit.Log("Switch", "toggled", "on", state.Get())
	})
	return root
}

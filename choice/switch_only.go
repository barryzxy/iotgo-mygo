package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SwitchOnly is a bare switch track with an accessibility label but no visible text.
func SwitchOnly(label string, on *bool) ui.Element {
	if on == nil || label == "" {
		panic("choice: " + who("SwitchOnly", label) + " needs a label and state")
	}
	state := ptrBool(on)
	root := ui.SwitchBase(state).Label(label).Style(s.NoShrink(true))
	root.Children(func() {
		track(state.Get)
	})
	kit.Change(root, sound.Toggle, func() {
		kit.Log("SwitchOnly", "toggled", "on", state.Get())
	})
	return root
}

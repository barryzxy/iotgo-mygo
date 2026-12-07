package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SwitchOnly is a bare switch track with an accessibility label but no visible
// text. Use it inside a SettingsPage item whose title already names the toggle.
func SwitchOnly(label string, on *bool) ui.Element {
	if on == nil || label == "" {
		panic("choice: " + who("SwitchOnly", label) + " needs a label and state")
	}
	root := ui.SwitchBase(on).Label(label).Style(s.NoShrink(true))
	shown := *on
	root.Children(func() {
		track(shown)
	})
	kit.Change(root, sound.Toggle, func() {
		kit.Log("SwitchOnly", "toggled", "on", *on)
	})
	return root
}

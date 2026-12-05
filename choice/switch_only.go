package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// SwitchOnly is a bare switch track with an accessibility label but no visible
// text. Use it inside a SettingsPage item whose title already names the toggle.
func SwitchOnly(c *ui.Context, label string, on *bool) ui.Element {
	if on == nil || label == "" {
		panic("choice: " + who("SwitchOnly", label) + " needs a label and state")
	}
	root := ui.SwitchBase(c, on).Label(label).Shrink(0)
	shown := *on
	root.Children(func() {
		track(c, shown)
	})
	if kit.Changed(root, sound.Toggle) {
		kit.Log("SwitchOnly", "toggled", "on", *on)
	}
	return root
}

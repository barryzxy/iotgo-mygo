package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToggleRow is a setting row with title, description and switch.
func ToggleRow(title, description string, on *bool) ui.Element {
	c := ui.Current()
	if on == nil || title == "" {
		panic("choice: " + who("ToggleRow", title) + " needs a title and state")
	}
	t := ui.Untrack(c.Theme)
	state := ptrBool(on)
	root := ui.SwitchBase(state).Label(title).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(2), 0))
	root.Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(title)
			if description != "" {
				kit.Muted(description)
			}
		})
		track(state.Get)
	})
	kit.Change(root, sound.Toggle, func() {
		kit.Log("ToggleRow", "toggled", "on", *on)
	})
	return root
}

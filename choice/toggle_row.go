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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	state := ptrBool(on)
	root := ui.SwitchBase(state).Label(title).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(2), 0))
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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

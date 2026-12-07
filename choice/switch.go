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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.SwitchBase(on).Label(label).Style(s.Gap(t.Space(2)))
	shown := *on
	root.Children(func() {
		track(shown)
		ui.Text(label)
	})
	kit.Change(root, sound.Toggle, func() {
		kit.Log("Switch", "toggled", "on", *on)
	})
	return root
}

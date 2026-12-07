package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TriState is off, on or mixed.
type TriState uint8

// The three states of a TriCheck.
const (
	TriOff TriState = iota
	TriOn
	TriMixed
)

// TriCheck is a check whose mark morphs to a dash.
func TriCheck(label string, state *TriState) ui.Element {
	c := ui.Current()
	if label == "" || state == nil || *state > TriMixed {
		panic("choice: TriCheck needs a label and a valid state")
	}
	t := c.Theme()
	on := *state == TriOn
	// TODO(mygo 1.0): ui.CheckboxBase takes a signal in 1.0, not a pointer: keep on in a *ui.Signal and pass it
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.CheckboxBase(&on).Label(label).Style(s.Gap(t.Space(2)))
	if *state == TriMixed {
		// TODO(mygo 1.0): Mixed is .AccessMixed(v); a check box of three states is ui.CheckboxState(sig, label) with ui.CheckMixed
		root.Mixed()
	}
	shown := *state
	root.Children(func() {
		box(root, shown == TriOn, shown == TriMixed)
		ui.Text(label)
	})
	kit.Change(root, sound.Toggle, func() {
		*state = TriOff
		if on {
			*state = TriOn
		}
		kit.Log("TriCheck", "toggled", "state", *state)
	})
	return root
}

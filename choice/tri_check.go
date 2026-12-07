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
	if label == "" || state == nil || *state > TriMixed {
		panic("choice: TriCheck needs a label and a valid state")
	}
	t := ui.Current().Theme()
	on := ui.NewSignal(*state == TriOn)
	root := ui.CheckboxBase(on).Label(label).Style(s.Gap(t.Space(2)))
	root.AccessMixed(func() bool { return *state == TriMixed })
	root.Children(func() {
		box(func() bool { return *state == TriOn }, func() bool { return *state == TriMixed })
		ui.Text(label)
	})
	kit.Change(root, sound.Toggle, func() {
		switch *state {
		case TriMixed:
			*state = TriOn
		case TriOn:
			*state = TriOff
		default:
			*state = TriOn
		}
		on.Set(*state == TriOn)
		kit.Log("TriCheck", "toggled", "state", *state)
	})
	return root
}
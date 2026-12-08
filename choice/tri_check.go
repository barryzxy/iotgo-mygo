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
	t := ui.Untrack(ui.Current().Theme)
	// *state 不跟动：两个读数各配一个信号，切换时在 handler 里一并刷新。
	on := ui.NewSignal(*state == TriOn)
	mixed := ui.NewSignal(*state == TriMixed)
	root := ui.CheckboxBase(on).Label(label).Style(s.Gap(t.Space(2)))
	root.AccessMixed(mixed.Get)
	root.Children(func() {
		box(on.Get, mixed.Get)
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
		mixed.Set(*state == TriMixed)
		kit.Log("TriCheck", "toggled", "state", *state)
	})
	return root
}

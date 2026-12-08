package choice

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RadioGroupOptions tune a RadioGroup.
type RadioGroupOptions struct {
	Row bool
}

// RadioGroup is radios in a row or column.
func RadioGroup(label string, options []string, selected *string, o RadioGroupOptions) ui.Element {
	c := ui.Current()
	distinct(who("RadioGroup", label), options)
	if label == "" || selected == nil || !slices.Contains(options, *selected) {
		panic("choice: " + who("RadioGroup", label) + " needs a label and a valid selection")
	}
	t := ui.Untrack(c.Theme)
	sel := ptrString(selected)
	var root ui.Element
	root = ui.RadioGroup(func() {
		for _, option := range options {
			opt := option
			el := Option(opt, opt, sel)
			el.OnChange(func() { root.SetChanged() })
		}
	}).Label(label)
	if o.Row {
		root.Style(s.Direction(s.Horizontal), s.Gap(t.Space(4)))
	}
	return root
}

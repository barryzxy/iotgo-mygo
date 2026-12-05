package choice

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// RadioGroupOptions tune a RadioGroup.
type RadioGroupOptions struct {
	// Row lays the options out side by side.
	Row bool
}

// RadioGroup is radios in a row or column.
func RadioGroup(c *ui.Context, label string, options []string, selected *string, o RadioGroupOptions) ui.Element {
	distinct(who("RadioGroup", label), options)
	if label == "" || selected == nil || !slices.Contains(options, *selected) {
		panic("choice: " + who("RadioGroup", label) + " needs a label and a valid selection")
	}
	t := c.Theme()
	changed := false
	root := ui.RadioGroup(c, func() {
		for _, option := range options {
			c.Key(option)
			changed = Option(c, option, option, selected).Changed() || changed
		}
	}).Label(label)
	if changed {
		root.SetChanged()
	}
	if o.Row {
		root.Row().Gap(t.Space(4))
	}
	return root
}

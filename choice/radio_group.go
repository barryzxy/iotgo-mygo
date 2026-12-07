package choice

import (
	s "github.com/egoist/mygo/style"

	"slices"

	"github.com/egoist/mygo/ui"
)

// RadioGroupOptions tune a RadioGroup.
type RadioGroupOptions struct {
	// Row lays the options out side by side.
	Row bool
}

// RadioGroup is radios in a row or column.
func RadioGroup(label string, options []string, selected *string, o RadioGroupOptions) ui.Element {
	c := ui.Current()
	distinct(who("RadioGroup", label), options)
	if label == "" || selected == nil || !slices.Contains(options, *selected) {
		panic("choice: " + who("RadioGroup", label) + " needs a label and a valid selection")
	}
	t := c.Theme()
	changed := false
	root := ui.RadioGroup(func() {
		for _, option := range options {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(option)
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			changed = Option(option, option, selected).Changed() || changed
		}
	}).Label(label)
	if changed {
		root.SetChanged()
	}
	if o.Row {
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Row is an attribute now: put s.Row(…) in the element's Style, given a signal or a function of the state
		root.Style(s.Direction(s.Horizontal)).Style(s.Gap(t.Space(4)))
	}
	return root
}

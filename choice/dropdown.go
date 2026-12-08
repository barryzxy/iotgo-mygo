package choice

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// Dropdown is a select whose popup scales in.
func Dropdown(label string, options []string, selected *string) ui.Element {
	root := Select(label, SelectOptions[string]{Items: options, Selected: selected})
	// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
	root.OnChange(func() {
		kit.Log("Dropdown", "selected", "index", slices.Index(options, *selected))
	})
	return root
}

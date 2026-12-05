package choice

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// Dropdown is a select whose popup scales in.
func Dropdown(c *ui.Context, label string, options []string, selected *string) ui.Element {
	root := Select(c, label, SelectOptions[string]{Items: options, Selected: selected})
	if root.Changed() {
		kit.Log("Dropdown", "selected", "index", slices.Index(options, *selected))
	}
	return root
}

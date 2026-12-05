package choice

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// SearchDropdownOptions tune a SearchDropdown.
type SearchDropdownOptions struct {
	// Placeholder fills the empty filter; "Search" when empty.
	Placeholder string
	// Empty shows when nothing matches; "No results" when empty.
	Empty string
}

// SearchDropdown is a select whose popup filters as you type.
func SearchDropdown(c *ui.Context, label string, options []string, selected *string, o SearchDropdownOptions) ui.Element {
	root := Select(c, label, SelectOptions[string]{
		Items: options, Selected: selected, Search: true,
		Placeholder: o.Placeholder, Empty: o.Empty,
	})
	if root.Changed() {
		kit.Log("SearchDropdown", "selected", "index", slices.Index(options, *selected))
	}
	return root
}

package input

import "github.com/egoist/mygo/ui"

// EditableTitleOptions tune an EditableTitle.
type EditableTitleOptions struct {
	// Placeholder shows while the title is empty.
	Placeholder string
}

// EditableTitle is a heading-sized inline edit.
func EditableTitle(value *string, o EditableTitleOptions) ui.Element {
	c := ui.Current()
	if o.Placeholder == "" {
		o.Placeholder = "Untitled"
	}
	return inlineEdit(value, ui.Untrack(c.Theme).Rem(1.5), true, o.Placeholder)
}

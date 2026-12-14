package input

import "github.com/egoist/mygo/ui"

// EditableTitleOptions 调整 EditableTitle。
type EditableTitleOptions struct {
	// Placeholder 在标题为空时显示。
	Placeholder string
}

// EditableTitle 是标题字号的行内编辑。
func EditableTitle(value *string, o EditableTitleOptions) ui.Element {
	c := ui.Current()
	if o.Placeholder == "" {
		o.Placeholder = "Untitled"
	}
	return inlineEdit(value, ui.Untrack(c.Theme).Rem(1.5), true, o.Placeholder)
}

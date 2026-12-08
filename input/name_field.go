package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// NameFieldOptions tune a NameField.
)

type NameFieldOptions struct {
	// Given and Family are placeholder copy.
	Given, Family string
}

// NameField edits given and family names in one row.
func NameField(given, family *string, o NameFieldOptions) ui.Element {
	c := ui.Current()
	if given == nil || family == nil {
		panic("input: NameField needs both values")
	}
	if o.Given == "" {
		o.Given = "Given name"
	}
	if o.Family == "" {
		o.Family = "Family name"
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		sig_given := ptrString(given)
		first := ui.TextInput(sig_given).Placeholder(o.Given).Style(s.Grow(1), s.Basis(0), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		wireChanged(root, first, nil)
		sig_family := ptrString(family)
		last := ui.TextInput(sig_family).Placeholder(o.Family).Style(s.Grow(1), s.Basis(0), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		wireChanged(root, last, nil)
	})
}

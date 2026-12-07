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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		sig_given := ptrString(given)
		first := ui.TextInput(sig_given).Placeholder(o.Given).Style(s.Grow(1), s.Basis(0), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		wireChanged(root, first, nil)
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		sig_family := ptrString(family)
		last := ui.TextInput(sig_family).Placeholder(o.Family).Style(s.Grow(1), s.Basis(0), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		wireChanged(root, last, nil)
	})
}

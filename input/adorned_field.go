package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// AdornedFieldOptions tune an AdornedField.
)

type AdornedFieldOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// AdornedField has prefix and suffix slots with focus tint.
func AdornedField(label string, value *string, prefix, suffix func(), o AdornedFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: AdornedField needs a value")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(0, t.Space(2)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		// Focus tint is a style pseudo-class in 1.0: the view runs once, and the
		// look still follows the caret.
		row.Style(s.Background(s.Palette.Background), s.FocusWithin(s.Background(s.Palette.Accent.Alpha(0.08))))
		row.Style(ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
		row.Children(func() {
			if prefix != nil {
				ui.Row().Children(prefix)
			}
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			sig_value := ptrString(value)
			in := ui.TextInputBase(sig_value).Placeholder(o.Placeholder).Style(s.Grow(1), s.Padding(t.Space(2), 0))
			wireChanged(root, in, nil)
			if suffix != nil {
				ui.Row().Children(suffix)
			}
		})
	})
}

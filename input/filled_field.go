package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// FilledFieldOptions tune a FilledField.
)

type FilledFieldOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// FilledField is a filled field whose color animates.
func FilledField(label string, value *string, o FilledFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: FilledField needs a value")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		sig_value := ptrString(value)
		in := ui.TextInputBase(sig_value).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius))
		bg := s.Palette.Surface
		if in.Focused() {
			bg = s.Palette.SurfaceHover
		}
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		in.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get))
		wireChanged(root, in, nil)
	})
}

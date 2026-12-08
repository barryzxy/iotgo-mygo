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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		sig_value := ptrString(value)
		in := ui.TextInputBase(sig_value).Placeholder(o.Placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius))
		bg := s.Palette.Surface
		if in.Focused() {
			bg = s.Palette.SurfaceHover
		}
		in.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get))
		wireChanged(root, in, nil)
	})
}

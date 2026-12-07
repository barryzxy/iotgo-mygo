package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AutosizeInputOptions tune an AutosizeInput.
type AutosizeInputOptions struct {
	// Placeholder is caller copy; MinWidth and MaxWidth bound the field.
	Placeholder        string
	MinWidth, MaxWidth float32
}

// AutosizeInput follows its text width with a transition.
func AutosizeInput(value *string, o AutosizeInputOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: AutosizeInput needs a value")
	}
	if o.MinWidth == 0 {
		o.MinWidth = c.Theme().Rem(8)
	}
	if o.MaxWidth == 0 {
		o.MaxWidth = c.Theme().Rem(40)
	}
	if !finite(float64(o.MinWidth)) || !finite(float64(o.MaxWidth)) || o.MinWidth <= 0 || o.MaxWidth < o.MinWidth {
		panic("input: AutosizeInput needs valid width bounds")
	}
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	return root.Children(func() {
		sig_value := ptrString(value)
		// The field is as wide as its text, which is laid out outside the window
		// and springs to the new width; both are read through the signal, so the
		// width keeps following what is typed.
		width := ui.AnimateTo(func() float32 {
			text := sig_value.Get()
			if text == "" {
				text = o.Placeholder
			}
			textWidth := ui.ShapeText(text, s.Of(), 0).Width
			return min(o.MaxWidth, max(o.MinWidth, textWidth+t.Space(6)))
		}, ui.Snappy)
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextInputBase(sig_value)
		in.Placeholder(o.Placeholder)
		in.Style(s.Width(width.Get), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		wireChanged(root, in, nil)
	})
}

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
		text := *value
		if text == "" {
			text = o.Placeholder
		}
		// TODO(mygo 1.0): c.MeasureText is gone: lay the text out with ui.ShapeText, or its spans with ui.ShapeRichText, and read its Width and Height
		textWidth, _ := c.MeasureText(0, ui.Span{Text: text})
		target := min(o.MaxWidth, max(o.MinWidth, textWidth+t.Space(6)))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		width := root.AnimateTo("width", target, ui.Snappy)
		// TODO(mygo 1.0): .Width(width) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextInputBase(value).Placeholder(o.Placeholder).Style(s.Width(width), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		changed(root, in)
	})
}

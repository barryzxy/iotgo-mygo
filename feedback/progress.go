package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Progress is a bar whose fill eases to the value.
)

func Progress(label string, value func() float64) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("feedback: Progress needs a label")
	}
	fraction("Progress", value())
	t := c.Theme()
	rad := t.Space(0.75)
	// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(rad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1.5)), s.Radius(rad), s.Background(s.Palette.Border), s.Overflow(s.Clip)).
		Role(ui.RoleProgress).Label(label).Range(0, 1, value())
	return root.Children(func() {
		// TODO(mygo 1.0): .Radius(rad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		fill := ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Top(0), s.Bottom(0), s.Radius(rad), s.Background(s.Palette.Accent))
		// TODO(mygo 1.0): .WidthPercent is an attribute now: put s.WidthPercent(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		shown := ui.AnimateTo(func() float32 { return fraction("Progress", value()) }, ui.Smooth)
		fill.Style(s.Width(func() s.Length { return s.Percent(shown.Get() * 100) }))
	})
}

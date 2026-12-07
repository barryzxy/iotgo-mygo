package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// UnderlineGrow grows an underline under text while hovered.
)

func UnderlineGrow(text string) ui.Element {
	c := ui.Current()
	if text == "" {
		panic("motion: UnderlineGrow needs text")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.AlignSelf(s.Start), s.Padding(0, 0, t.Space(1), 0))
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	on := root.Hovered()
	return root.Children(func() {
		ui.Text(text)
		// TODO(mygo 1.0): .Height(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Radius(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		line := ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Bottom(0), s.Height(t.Space(0.5)), s.Radius(t.Space(0.25)), s.Background(s.Palette.Accent))
		// TODO(mygo 1.0): .WidthPercent is an attribute now: put s.WidthPercent(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		line.Style(s.Width(s.Percent(line.AnimateTo("grow", 100*unit(on), ui.Snappy))))
	})
}

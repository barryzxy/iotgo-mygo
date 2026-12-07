package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LevelOptions tune a Level.
type LevelOptions struct {
	// Label precedes the level number.
	Label string
}

// Level pairs a level number with a progress bar.
func Level(level int, progress float64, o LevelOptions) ui.Element {
	c := ui.Current()
	if o.Label == "" {
		o.Label = "Level"
	}
	if level < 0 || !finite(progress) || progress < 0 || progress > 1 {
		panic("display: Level needs a nonnegative level and progress")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Textf("%s %d", o.Label, level).Style(s.FontWeight(s.Bold))
		// TODO(mygo 1.0): .Height(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(2)), s.Radius(999), s.Background(s.Palette.Surface), s.Overflow(s.Clip)).Children(func() {
			// TODO(mygo 1.0): .Height(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			fill := ui.Box().Style(s.Height(t.Space(2)), s.Basis(0), s.Radius(999), s.Background(s.Palette.Accent))
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			shown := fill.AnimateTo("fill", float32(progress), ui.Snappy)
			// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
			fill.Style(s.Grow(shown))
			// TODO(mygo 1.0): .Grow(1 - shown) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Grow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Basis(0), s.Grow(1-shown))
		})
	})
}

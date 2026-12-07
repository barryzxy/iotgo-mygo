package input

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NoteInput is a borderless text area with a fading placeholder.
func NoteInput(value *string, placeholder string) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: NoteInput needs a value")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .MinHeight(t.Rem(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Width(s.Fill), s.MinHeight(t.Rem(10)))
	return root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextAreaBase(value).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(t.Space(3)))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		in.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Tick)
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *value == "" {
			// TODO(mygo 1.0): .Left(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Top(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			placeholderText := ui.Text(placeholder).Style(s.Position(s.Absolute), s.Left(t.Space(3)), s.Top(t.Space(3)), s.TextColor(s.Palette.TextMuted)).PassThrough(true)
			alpha := 1.0
			if in.Focused() {
				alpha = 0.35
			}
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			placeholderText.Style(ui.LiveOpacity(placeholderText.AnimateTo("fade", float32(alpha), ui.Snappy)))
		}
	})
}

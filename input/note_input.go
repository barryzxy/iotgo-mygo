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
		sig_value := ptrString(value)
		in := ui.TextAreaBase(sig_value)
		in.Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(t.Space(3)))
		focused := ui.NewSignal[bool](false)
		in.Element.OnFocus(func(on bool) { focused.Set(on) })
		in.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Tick)
		})
		// the placeholder only stands while the note is empty
		ui.Show(func() bool { return sig_value.Get() == "" }, func() {
			// TODO(mygo 1.0): .Left(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Top(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			placeholderText := ui.Text(placeholder)
			placeholderText.Style(s.Position(s.Absolute), s.Left(t.Space(3)), s.Top(t.Space(3)), s.TextColor(s.Palette.TextMuted))
			placeholderText.PassThrough(true)
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			placeholderText.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 {
				if focused.Get() {
					return 0.35
				}
				return 1
			}, ui.Snappy).Get))
		})
	})
}

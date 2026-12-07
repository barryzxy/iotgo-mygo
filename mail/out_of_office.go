package mail

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AutoReply is one automatic reply configuration.
type AutoReply struct {
	Enabled    bool
	Start, End time.Time
	Message    string
}

// OutOfOfficeOptions word the switch, fields and status line.
type OutOfOfficeOptions struct{ Enabled, Start, End, Message, Range, Off, DateFormat string }

// OutOfOffice edits automatic reply dates and message; cue Toggle.
func OutOfOffice(value *AutoReply, o OutOfOfficeOptions) ui.Element {
	c := ui.Current()
	if value == nil || value.Start.IsZero() || value.End.IsZero() || value.End.Before(value.Start) {
		panic("mail: OutOfOffice needs a valid range")
	}
	def(&o.Enabled, "Out of office")
	def(&o.Start, "Start")
	def(&o.End, "End")
	def(&o.Message, "Message")
	def(&o.Range, "Replying %s – %s")
	def(&o.Off, "Automatic replies are off")
	def(&o.DateFormat, "Jan 2")
	t := c.Theme()
	root := card()
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		head := kit.Press(ui.ButtonBase().Label(o.Enabled).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(3))).Checked(value.Enabled))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		head.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, 0.6*unit(head.Hovered())) }, ui.Snappy).Get))
		head.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
				ink := s.Palette.TextMuted
				if value.Enabled {
					ink = s.Palette.Warning
				}
				tile("plane-takeoff", ink)
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Enabled).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.SingleLine(true))
					status := o.Off
					if value.Enabled {
						status = fmt.Sprintf(o.Range, value.Start.Format(o.DateFormat), value.End.Format(o.DateFormat))
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(status).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
				})
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				track(ui.Box().Style(s.Width(t.Space(9)), s.Height(t.Space(5))).Style(s.NoShrink(true), s.Radius(999)), value.Enabled, head.Hovered())
			})
		})
		// TODO(mygo 1.0): this handler changes value.Enabled, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		head.OnClick(func() {
			value.Enabled = !value.Enabled
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("OutOfOffice", "toggled", "enabled", value.Enabled)
		})
		layout.Collapse(value.Enabled, func() {
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): ui.DateInput takes a signal in 1.0, not a pointer: keep value.Start in a *ui.Signal and pass it
					start := ui.DateInput(&value.Start).Label(o.Start).Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
					glyph("arrow-right", 14).Style(s.TextColor(s.Palette.TextMuted))
					// TODO(mygo 1.0): ui.DateInput takes a signal in 1.0, not a pointer: keep value.End in a *ui.Signal and pass it
					end := ui.DateInput(&value.End).Label(o.End).Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
					// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
					if start.Changed() || end.Changed() {
						if value.End.Before(value.Start) {
							// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
							if start.Changed() {
								value.End = value.Start
							} else {
								value.Start = value.End
							}
						}
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("OutOfOffice", "dates")
					}
				})
				// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep value.Message in a *ui.Signal and pass it
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				in := ui.TextArea(&value.Message).Placeholder(o.Message).Lines(3, 6).Label(o.Message).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill))
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				in.OnChange(func() {
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("OutOfOffice", "edited", "runes", utf8.RuneCountInString(value.Message))
				})
			})
		})
	})
	return root
}

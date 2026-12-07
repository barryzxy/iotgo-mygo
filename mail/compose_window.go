package mail

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Compose is one outgoing message.
type Compose struct {
	To, Subject, Body string
}

// ComposeWindowOptions word the window and its fields.
type ComposeWindowOptions struct{ Title, To, Subject, Body, Send string }

// ComposeWindow edits and sends mail; cue Send.
func ComposeWindow(value *Compose, o ComposeWindowOptions) (root, send ui.Element) {
	c := ui.Current()
	if value == nil {
		panic("mail: ComposeWindow needs a value")
	}
	def(&o.Title, "New message")
	def(&o.To, "To")
	def(&o.Subject, "Subject")
	def(&o.Body, "Message")
	def(&o.Send, "Send")
	t := c.Theme()
	root = card()
	root.Children(func() {
		kit.CardHead("pen-line", o.Title, nil)
		field := func(label string, text *string) ui.Element {
			var in ui.Element
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(s.Palette.
				Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(label).Style(s.FontSize(t.Rem(0.8)), s.Width(t.Space(14)), s.NoShrink(true), s.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				in = ui.TextInputBase(text).Placeholder(label).Label(label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
			})
			return in
		}
		to := field(o.To, &value.To)
		subject := field(o.Subject, &value.Subject)
		// TODO(mygo 1.0): ui.TextAreaBase takes a signal in 1.0, not a pointer: keep value.Body in a *ui.Signal and pass it
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		body := ui.TextAreaBase(&value.Body).Placeholder(o.Body).
			Lines(5, 10).Label(o.Body).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(3)))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if to.Changed() || subject.Changed() || body.Changed() {
			root.SetChanged()
		}
		_, err := mail.ParseAddress(value.To)
		valid := err == nil && strings.TrimSpace(value.Subject) != "" && strings.TrimSpace(value.Body) != ""
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			send = kit.Press(ui.ButtonBase().Label(o.Send).Style(s.Padding(t.Space(2), t.Space(4)), s.Radius(999), s.TextColor(s.Palette.AccentText)).Disabled(!valid))
			send.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(send.Hovered())) }, ui.Snappy).Get))
			send.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Send).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
					glyph("send", 14)
				})
			})
		})
	})
	send.OnClick(func() {
		send.SetChanged()
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("ComposeWindow", "sent", "bodyRunes", utf8.RuneCountInString(value.Body))
	})
	return root, send
}

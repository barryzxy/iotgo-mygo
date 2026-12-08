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
	t := ui.Untrack(c.Theme)
	// The fields edit the host's strings through signals: the input binds the
	// signal, the signal writes the field, and a field the app changes from
	// outside is followed each frame (see ptrString).
	toSig := ptrString(&value.To)
	subjectSig := ptrString(&value.Subject)
	bodySig := ptrString(&value.Body)
	// Whether the message can go out is read where the button is disabled, so
	// typing at any field re-enables it without the view running again.
	valid := func() bool {
		_, err := mail.ParseAddress(toSig.Get())
		return err == nil && strings.TrimSpace(subjectSig.Get()) != "" && strings.TrimSpace(bodySig.Get()) != ""
	}
	root = card()
	root.Children(func() {
		kit.CardHead("pen-line", o.Title, nil)
		field := func(label string, text *ui.Signal[string]) {
			var in ui.Element
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(s.Palette.
				Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				kit.Muted(label).Style(s.FontSize(t.Rem(0.8)), s.Width(t.Space(14)), s.NoShrink(true), s.SingleLine(true))
				in = ui.TextInputBase(text).Placeholder(label).Label(label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
			})
			// An edit is the caller's news: report it up so a host watching the
			// card's changes sees the draft move.
			in.OnChange(func() { root.SetChanged() })
		}
		field(o.To, toSig)
		field(o.Subject, subjectSig)
		body := ui.TextAreaBase(bodySig).Placeholder(o.Body).
			Lines(5, 10).Label(o.Body).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(3)))
		body.OnChange(func() { root.SetChanged() })
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			send = kit.Press(ui.ButtonBase().Label(o.Send).Style(s.Padding(t.Space(2), t.Space(4)), s.Radius(999), s.TextColor(s.Palette.AccentText)).Disabled(func() bool { return !valid() }))
			hot := kit.Hover(send)
			send.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(hot.Get())) }, ui.Snappy).Get))
			send.Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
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
		kit.Log("ComposeWindow", "sent", "bodyRunes", utf8.RuneCountInString(bodySig.Peek()))
	})
	return root, send
}

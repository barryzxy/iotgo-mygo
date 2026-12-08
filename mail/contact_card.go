package mail

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContactCardOptions word the actions and field names.
type ContactCardOptions struct{ Call, Message, Email, Phone string }

// ContactCard shows avatar, name, fields and actions; cue Tap.
func ContactCard(person Contact, action *string, o ContactCardOptions) ui.Element {
	c := ui.Current()
	validContact("ContactCard", person)
	if action == nil {
		panic("mail: ContactCard needs action state")
	}
	def(&o.Call, "Call")
	def(&o.Message, "Message")
	def(&o.Email, "Email")
	def(&o.Phone, "Phone")
	t := c.Theme()
	root := card()
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(4), t.Space(3), t.Space(3), t.Space(3))).Children(func() {
			avatar(person.Name, 16)
			// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(person.Name).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.Padding(t.Space(1), 0, 0, 0))
			if person.Role != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(person.Role).Style(s.FontSize(t.Rem(0.78)))
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(6)), s.Justify(s.Center), s.Padding(0, t.Space(3), t.Space(3), t.Space(3))).Children(func() {
			for _, item := range []struct{ label, mark, id string }{{o.Call, "phone", "call"}, {o.Message, "message-square", "message"}} {
				b := roundAction(item.label, item.mark, s.Palette.Accent.Alpha(0.12), s.Palette.Accent)
				// TODO(mygo 1.0): this handler changes *action, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*action = item.id
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("ContactCard", "action", "id", item.id)
				})
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		fields := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0))
		fields.Children(func() {
			for _, f := range []struct{ name, mark, value string }{{o.Email, "mail", person.Email}, {o.Phone, "phone", person.Phone}} {
				if f.value == "" {
					continue
				}
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3))).Children(func() {
					glyph(f.mark, 14).Style(s.TextColor(s.Palette.TextMuted))
					// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(f.name).Style(s.FontSize(t.Rem(0.68)))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(f.value).Style(s.FontSize(t.Rem(0.82)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					})
				})
			}
		})
	})
	return root
}

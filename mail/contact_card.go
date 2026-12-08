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
	t := ui.Untrack(c.Theme)
	// The chosen action goes back to the host through a signal, as the view is
	// made once and nothing here shows it.
	act := ptrString(action)
	root := card()
	root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(4), t.Space(3), t.Space(3), t.Space(3))).Children(func() {
			avatar(person.Name, 16)
			ui.Text(person.Name).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.Padding(t.Space(1), 0, 0, 0))
			if person.Role != "" {
				kit.Muted(person.Role).Style(s.FontSize(t.Rem(0.78)))
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(6)), s.Justify(s.Center), s.Padding(0, t.Space(3), t.Space(3), t.Space(3))).Children(func() {
			for _, item := range []struct{ label, mark, id string }{{o.Call, "phone", "call"}, {o.Message, "message-square", "message"}} {
				b := roundAction(item.label, item.mark, s.Palette.Accent.Alpha(0.12), s.Palette.Accent)
				kit.Click(b, sound.Tap, func() {
					act.Set(item.id)
					root.SetChanged()
					kit.Log("ContactCard", "action", "id", item.id)
				})
			}
		})
		fields := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0))
		fields.Children(func() {
			for _, f := range []struct{ name, mark, value string }{{o.Email, "mail", person.Email}, {o.Phone, "phone", person.Phone}} {
				if f.value == "" {
					continue
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3))).Children(func() {
					glyph(f.mark, 14).Style(s.TextColor(s.Palette.TextMuted))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
						kit.Muted(f.name).Style(s.FontSize(t.Rem(0.68)))
						ui.Text(f.value).Style(s.FontSize(t.Rem(0.82)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					})
				})
			}
		})
	})
	return root
}

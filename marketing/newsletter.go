package marketing

import (
	"fmt"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NewsletterOptions word the signup band.
type NewsletterOptions struct{ Title, Text, Label, Send, Sent, Note string }

// Newsletter signs up a valid email; cue Success.
func Newsletter(email *string, sent *bool, o NewsletterOptions) (root, send ui.Element) {
	c := ui.Current()
	def(&o.Title, "Get the monthly letter")
	if email == nil || sent == nil {
		panic(fmt.Sprintf("marketing: Newsletter %q needs an email and a sent state", o.Title))
	}
	def(&o.Label, "Email address")
	def(&o.Send, "Subscribe")
	def(&o.Sent, "You're on the list")
	t := c.Theme()
	root = card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(6), t.Space(5)), s.Background(t.Background.Mix(t.Accent, 0.04))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile("mail", s.Palette.Accent, t.Space(11))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(o.Title).Style(s.FontSize(t.Rem(1.05)), s.FontWeight(s.Bold), s.Width(s.Fill))
				if o.Text != "" {
					kit.Muted(o.Text).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.Wrap(true))
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			in := emailField(o.Label, email)
			in.OnChange(func() {
				*sent = false
				root.SetChanged()
				kit.Log("Newsletter", "edited", "runes", utf8.RuneCountInString(*email))
			})
			ok := validEmail(*email) && !*sent
			send = action(o.Send, "arrow-right", true, t.Space(60)).Disabled(!ok).Key("send")
			if (send.Clicked() || in.Submitted()) && ok {
				*sent = true
				root.SetChanged()
				sound.Play(sound.Success)
				kit.Log("Newsletter", "subscribed")
			}
		})
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			if *sent {
				note := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.Success)).Key("sent")
				kit.Arrive(note, s.Transform{Y: t.Space(1.5)}, 0).Children(func() {
					glyph("circle-check", 16)
					ui.Text(o.Sent).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
				})
			} else if o.Note != "" {
				kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.74)), s.Width(s.Fill), s.Wrap(true))
			}
		})
	})
	return root, send
}

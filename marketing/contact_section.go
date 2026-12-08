package marketing

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContactInfo is one way to reach the team.
type ContactInfo struct{ Icon, Label, Value string }

// ContactForm is a visitor's message.
type ContactForm struct{ Name, Email, Text string }

// ContactSectionOptions word the section.
type ContactSectionOptions struct{ Title, Text, Name, Email, Message, Send, Sent string }

// ContactSection is contact info beside a form; cue Success.
func ContactSection(info []ContactInfo, form *ContactForm, sent *bool, o ContactSectionOptions) (root, send ui.Element) {
	c := ui.Current()
	def(&o.Title, "Get in touch")
	def(&o.Name, "Your name")
	def(&o.Email, "Email address")
	def(&o.Message, "How can we help?")
	def(&o.Send, "Send message")
	def(&o.Sent, "Thanks, we will reply within a day")
	if form == nil || sent == nil {
		panic(fmt.Sprintf("marketing: ContactSection %q needs a form and a sent state", o.Title))
	}
	labels := make([]string, len(info))
	for i, in := range info {
		if strings.TrimSpace(in.Icon) == "" || strings.TrimSpace(in.Value) == "" {
			panic(fmt.Sprintf("marketing: ContactSection %q item %q needs an icon and a value", o.Title, in.Label))
		}
		labels[i] = in.Label
	}
	unique("ContactSection", labels)
	t := c.Theme()
	root = card().Style(s.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(6))).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(t.Space(44)), s.MinWidth(0), s.Gap(t.Space(3))).Children(func() {
				ui.Text(o.Title).Style(s.FontSize(t.Rem(1.2)), s.FontWeight(s.Bold), s.Width(s.Fill))
				if o.Text != "" {
					kit.Muted(o.Text).Style(s.FontSize(t.Rem(0.82)), s.Width(s.Fill), s.Wrap(true))
				}
				list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(1), 0, 0, 0))
				list.Children(func() {
					for i, in := range info {
						r := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center))
						kit.Stagger(list, r, i).Children(func() {
							tile(in.Icon, s.Palette.Accent, t.Space(9))
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
								kit.Muted(in.Label).Style(s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
								ui.Text(in.Value).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill))
							})
						})
					}
				})
			})
			col := ui.Column().Style(s.Grow(1), s.Basis(t.Space(56)), s.MinWidth(0), s.Gap(t.Space(2.5)))
			w := col.LayoutBounds().W
			kit.Settle(col, []float32{w}, func() []float32 { return []float32{col.LayoutBounds().W} })
			room := t.Space(60)
			if w > 0 {
				room = max(t.Space(10), min(room, w-2*t.Space(4)-16-t.Space(1.5)))
			}
			col.Children(func() {
				name := fieldIn(ui.Row().Style(s.Width(s.Fill), s.MinWidth(0)), o.Name, "user", &form.Name)
				email := fieldIn(ui.Row().Style(s.Width(s.Fill), s.MinWidth(0)), o.Email, "mail", &form.Email)
				frame := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background))
				frame.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
				var text ui.Element
				frame.Children(func() {
					text = ui.TextAreaBase(&form.Text).Placeholder(o.Message).Lines(3, 6).Label(o.Message).Style(s.FontSize(t.Rem(0.86)), s.Width(s.Fill))
				})
				if name.Changed() || email.Changed() || text.Changed() {
					*sent = false
					root.SetChanged()
					kit.Log("ContactSection", "edited", "runes", utf8.RuneCountInString(form.Name+form.Email+form.Text))
				}
				ok := strings.TrimSpace(form.Name) != "" && validEmail(form.Email) && strings.TrimSpace(form.Text) != "" && !*sent
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					send = action(o.Send, "send", true, room).Disabled(!ok)
				}).Key("send")
				if (send.Clicked() || name.Submitted() || email.Submitted()) && ok {
					*sent = true
					root.SetChanged()
					sound.Play(sound.Success)
					kit.Log("ContactSection", "sent")
				}
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					if *sent {
						note := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.Success)).Key("sent")
						kit.Arrive(note, s.Transform{Y: t.Space(1.5)}, 0).Children(func() {
							glyph("circle-check", 16)
							ui.Text(o.Sent).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
						})
					}
				})
			})
		})
	})
	return root, send
}

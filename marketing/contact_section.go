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
	// The form fields and sent flag are mirrored in signals: the fields edit
	// the signals in place, and the button and note bind to them.
	nameIn, emailIn, textIn := ptrString(&form.Name), ptrString(&form.Email), ptrString(&form.Text)
	done := ptrBool(sent)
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
			// The width settles after the first paint; the bound follows it.
			w := ui.NewSignal(col.LayoutBounds().W)
			kit.Settle(col, []float32{w.Peek()}, func() []float32 {
				w.Set(col.LayoutBounds().W)
				return []float32{w.Peek()}
			})
			room := func() float32 {
				if width := w.Get(); width > 0 {
					return max(t.Space(10), min(t.Space(60), width-2*t.Space(4)-16-t.Space(1.5)))
				}
				return t.Space(60)
			}
			col.Children(func() {
				name := fieldIn(ui.Row().Style(s.Width(s.Fill), s.MinWidth(0)), o.Name, "user", nameIn)
				email := fieldIn(ui.Row().Style(s.Width(s.Fill), s.MinWidth(0)), o.Email, "mail", emailIn)
				frame := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background))
				frame.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
				var message *ui.TextAreaElement
				frame.Children(func() {
					message = ui.TextAreaBase(textIn).Placeholder(o.Message)
					message.Lines(3, 6)
					message.Label(o.Message)
					message.Style(s.FontSize(t.Rem(0.86)), s.Width(s.Fill))
				})
				edited := func() {
					done.Set(false)
					kit.Log("ContactSection", "edited", "runes", utf8.RuneCountInString(nameIn.Peek()+emailIn.Peek()+textIn.Peek()))
				}
				name.OnChange(edited)
				email.OnChange(edited)
				message.OnChange(edited)
				ok := func() bool {
					return strings.TrimSpace(nameIn.Get()) != "" && validEmail(emailIn.Get()) &&
						strings.TrimSpace(textIn.Get()) != "" && !done.Get()
				}
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					send = action(o.Send, "send", true, room).Disabled(func() bool { return !ok() })
				}).Key("send")
				submit := func() {
					if !ok() {
						return
					}
					done.Set(true)
					sound.Play(sound.Success)
					kit.Log("ContactSection", "sent")
				}
				send.OnClick(submit)
				name.OnSubmit(submit)
				email.OnSubmit(submit)
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Show(done.Get, func() {
						note := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.Success)).Key("sent")
						kit.Arrive(note, s.Transform{Y: t.Space(1.5)}, 0).Children(func() {
							glyph("circle-check", 16)
							ui.Text(o.Sent).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
						})
					})
				})
			})
		})
	})
	return root, send
}

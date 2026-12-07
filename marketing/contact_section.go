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
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(6))).Children(func() {
			// TODO(mygo 1.0): .Basis(t.Space(44)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.Basis(t.Space(44)), s.MinWidth(0), s.Gap(t.Space(3))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Title).Style(s.FontSize(t.Rem(1.2)), s.FontWeight(s.Bold), s.Width(s.Fill))
				if o.Text != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Text).Style(s.FontSize(t.Rem(0.82)), s.Width(s.Fill), s.Wrap(true))
				}
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(1), 0, 0, 0))
				list.Children(func() {
					for i, in := range info {
						// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						r := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center))
						kit.Stagger(list, r, i).Children(func() {
							tile(in.Icon, s.Palette.Accent, t.Space(9))
							// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(in.Label).Style(s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(in.Value).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill))
							})
						})
					}
				})
			})
			// TODO(mygo 1.0): .Basis(t.Space(56)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				frame := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				frame.Border(1, frame.AnimateColor("ring", t.Border.Mix(t.Accent, unit(frame.FocusWithin())), ui.Snappy))
				var text ui.Element
				frame.Children(func() {
					// TODO(mygo 1.0): ui.TextAreaBase takes a signal in 1.0, not a pointer: keep form.Text in a *ui.Signal and pass it
					// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					text = ui.TextAreaBase(&form.Text).Placeholder(o.Message).Lines(3, 6).Label(o.Message).Style(s.FontSize(t.Rem(0.86)), s.Width(s.Fill))
				})
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				if name.Changed() || email.Changed() || text.Changed() {
					*sent = false
					root.SetChanged()
					kit.Log("ContactSection", "edited", "runes", utf8.RuneCountInString(form.Name+form.Email+form.Text))
				}
				ok := strings.TrimSpace(form.Name) != "" && validEmail(form.Email) && strings.TrimSpace(form.Text) != "" && !*sent
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("send")
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					send = action(o.Send, "send", true, room).Disabled(!ok)
				})
				// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
				if (send.Clicked() || name.Submitted() || email.Submitted()) && ok {
					*sent = true
					root.SetChanged()
					sound.Play(sound.Success)
					kit.Log("ContactSection", "sent")
				}
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					if *sent {
						c.Key("sent")
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						note := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.Success))
						// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
						kit.Arrive(note, s.Transform{Y: t.Space(1.5)}, 0).Children(func() {
							glyph("circle-check", 16)
							// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(o.Sent).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
						})
					}
				})
			})
		})
	})
	return root, send
}

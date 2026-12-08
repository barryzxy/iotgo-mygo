package form

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Contact is the value a ContactForm edits.
type Contact struct{ Name, Email, Message string }

// ContactFormOptions tune a ContactForm.
type ContactFormOptions struct {
	// Labels first, then the error messages.
	Name, Email, Message, Send          string
	NameError, EmailError, MessageError string
}

// ContactForm takes name, email and message; Send enables when valid.
func ContactForm(value *Contact, o ContactFormOptions) (root, send ui.Element) {
	c := ui.Current()
	if value == nil {
		panic("form: ContactForm needs a value")
	}
	def(&o.Name, "Name")
	def(&o.Email, "Email")
	def(&o.Message, "Message")
	def(&o.Send, "Send")
	def(&o.NameError, "Enter your name.")
	def(&o.EmailError, "Enter a valid email address.")
	def(&o.MessageError, "Write a message.")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	root.Children(func() {
		entry(o.Name, when(blank(value.Name), o.NameError), func() ui.Element {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep value.Name in a *ui.Signal and pass it
			in := ui.TextInput(&value.Name).Style(s.Width(s.Fill))
			edited(root, in)
			return in
		})
		entry(o.Email, when(!emailPattern.MatchString(value.Email), o.EmailError), func() ui.Element {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep value.Email in a *ui.Signal and pass it
			in := ui.TextInput(&value.Email).Style(s.Width(s.Fill))
			edited(root, in)
			return in
		})
		entry(o.Message, when(blank(value.Message), o.MessageError), func() ui.Element {
			// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep value.Message in a *ui.Signal and pass it
			in := ui.TextArea(&value.Message).Lines(4, 8).Style(s.Width(s.Fill))
			edited(root, in)
			return in
		})
		ok := !blank(value.Name) && emailPattern.MatchString(value.Email) && !blank(value.Message)
		send = primary(o.Send).Disabled(!ok)
	})
	kit.Click(send, sound.Send, func() {
		kit.Log("ContactForm", "send", "message", len(value.Message))
	})
	return root, send
}

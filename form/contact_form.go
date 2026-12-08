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
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	name, email, message := ptrString(&value.Name), ptrString(&value.Email), ptrString(&value.Message)
	// The view is made once, so what Send and the messages say follows the
	// three signals the inputs edit.
	root.Children(func() {
		entry(o.Name, func() string { return when(blank(name.Get()), o.NameError) }, func() ui.Element {
			return ui.TextInput(name).Style(s.Width(s.Fill))
		})
		entry(o.Email, func() string { return when(!emailPattern.MatchString(email.Get()), o.EmailError) }, func() ui.Element {
			return ui.TextInput(email).Style(s.Width(s.Fill))
		})
		entry(o.Message, func() string { return when(blank(message.Get()), o.MessageError) }, func() ui.Element {
			return ui.TextArea(message).Lines(4, 8).Style(s.Width(s.Fill))
		})
		send = primary(o.Send).Disabled(func() bool {
			return blank(name.Get()) || !emailPattern.MatchString(email.Get()) || blank(message.Get())
		})
	})
	kit.Click(send, sound.Send, func() {
		kit.Log("ContactForm", "send", "message", len(value.Message))
	})
	return root, send
}

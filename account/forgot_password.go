package account

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ForgotPasswordOptions word the recovery form.
type ForgotPasswordOptions struct{ Title, Subtitle, Email, Send, Sent string }

// ForgotPassword sends a recovery link; cue Send.
func ForgotPassword(email *string, o ForgotPasswordOptions) (root, send ui.Element) {
	c := ui.Current()
	if email == nil {
		panic("account: ForgotPassword needs email")
	}
	def(&o.Title, "Forgot your password?")
	def(&o.Subtitle, "We will email you a link to reset it.")
	def(&o.Email, "Email")
	def(&o.Send, "Send link")
	def(&o.Sent, "Link sent. Check your inbox.")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	sent := ui.Local(root, "sent", func() bool { return false })
	root.Children(func() {
		head("key-round", o.Title, o.Subtitle)
		in := field(o.Email, "mail", email, false)
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if in.Changed() {
			*sent = false
			root.SetChanged()
		}
		send = primary(o.Send, "send").Style(s.Width(s.Fill)).Disabled(!validEmail(*email))
		if *sent {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("sent")
			note("mail-check", o.Sent, s.Palette.Success)
		}
	})
	if send.Clicked() && validEmail(*email) {
		*sent = true
		send.SetChanged()
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("ForgotPassword", "sent")
	}
	return root, send
}

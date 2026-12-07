package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChangeEmailOptions word the card; Current shows the present address.
type ChangeEmailOptions struct{ Title, Current, Email, Verify, Sent string }

// ChangeEmail verifies a new email; cue Send.
func ChangeEmail(email *string, o ChangeEmailOptions) (root, verify ui.Element) {
	c := ui.Current()
	if email == nil {
		panic("account: ChangeEmail needs email")
	}
	def(&o.Title, "Change email")
	def(&o.Email, "New email")
	def(&o.Verify, "Verify")
	def(&o.Sent, "We sent a confirmation link to %s.")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	sent := ui.NewSignal[string]("")
	onFrame(func() string { return *email }, func(cur, was string) {
		if cur != was && sent.Get() != "" && sent.Get() != cur {
			sent.Set("")
			root.SetChanged()
		}
	})
	root.Children(func() {
		head("mail", o.Title, o.Current)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.End)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				in := field(o.Email, "at-sign", email, false)
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				in.OnChange(func() {
					if sent.Get() != "" && sent.Get() != *email {
						sent.Set("")
					}
					root.SetChanged()
				})
			})
			verify = primary(o.Verify, "send").Disabled(!validEmail(*email))
		})
		ui.Show(func() bool { return sent.Get() != "" && sent.Get() == *email }, func() {
			note("mail-check", fmt.Sprintf(o.Sent, sent.Get()), s.Palette.Success).Key("sent")
		})
	})
	verify.OnClick(func() {
		if validEmail(*email) {
			sent.Set(*email)
			verify.SetChanged()
			root.SetChanged()
			sound.Play(sound.Send)
			kit.Log("ChangeEmail", "verify")
		}
	})
	return root, verify
}

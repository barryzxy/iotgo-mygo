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
	t := ui.Untrack(c.Theme)
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	mail := ptrString(email)
	sent := ui.NewSignal[bool](false)
	root.Children(func() {
		head("key-round", o.Title, o.Subtitle)
		// 地址改动清掉“已发送”：提示与可用态都读信号。
		in := fieldSignal(o.Email, "mail", mail, false)
		in.OnChange(func() {
			sent.Set(false)
			root.SetChanged()
		})
		send = primary(o.Send, "send").Style(s.Width(s.Fill)).Disabled(func() bool { return !validEmail(mail.Get()) })
		ui.Show(sent.Get, func() {
			note("mail-check", o.Sent, s.Palette.Success).Key("sent")
		})
	})
	send.OnClick(func() {
		if validEmail(mail.Get()) {
			sent.Set(true)
			send.SetChanged()
			root.SetChanged()
			sound.Play(sound.Send)
			kit.Log("ForgotPassword", "sent")
		}
	})
	return root, send
}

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
	t := ui.Untrack(c.Theme)
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	// 地址与“发过”都读信号：可用态与提示块都绑在它们上面。
	mail := ptrString(email)
	sent := ui.NewSignal[string]("")
	onFrame(func() string { return *email }, func(cur, was string) {
		if cur != was && sent.Get() != "" && sent.Get() != cur {
			sent.Set("")
			root.SetChanged()
		}
	})
	root.Children(func() {
		head("mail", o.Title, o.Current)
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.End)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				fieldSignal(o.Email, "at-sign", mail, false)
			})
			verify = primary(o.Verify, "send").Disabled(func() bool { return !validEmail(mail.Get()) })
		})
		// 提示只在“发过且地址没再改”时出现：两个信号都在看。
		ui.DynamicOn(sent.Get, func(v string) {
			ui.Show(func() bool { return v != "" && v == mail.Get() }, func() {
				note("mail-check", fmt.Sprintf(o.Sent, v), s.Palette.Success).Key("sent")
			})
		})
	})
	verify.OnClick(func() {
		if validEmail(mail.Get()) {
			sent.Set(mail.Get())
			verify.SetChanged()
			root.SetChanged()
			sound.Play(sound.Send)
			kit.Log("ChangeEmail", "verify")
		}
	})
	return root, verify
}

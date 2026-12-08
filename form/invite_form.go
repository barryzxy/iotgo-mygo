package form

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InviteFormOptions tune an InviteForm.
type InviteFormOptions struct {
	// Labels, placeholder, button copy and the bad-address error.
	Emails, Placeholder, Role, Send, EmailError string
}

// InviteForm collects emails as chips and a role to invite.
func InviteForm(emails *[]string, role *string, roles []string, o InviteFormOptions) (root, send ui.Element) {
	c := ui.Current()
	if emails == nil || role == nil || len(roles) == 0 {
		panic("form: InviteForm needs emails, a role and roles")
	}
	def(&o.Emails, "Emails")
	def(&o.Placeholder, "name@team.com, then Enter")
	def(&o.Role, "Role")
	def(&o.Send, "Send invites")
	def(&o.EmailError, "Remove the addresses that are not emails.")
	t := c.Theme()
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	draft := ui.NewSignal("")
	root.Children(func() {
		bad := slices.ContainsFunc(*emails, func(e string) bool { return !emailPattern.MatchString(e) })
		FieldGroup(o.Emails, FieldGroupOptions{Error: when(bad, o.EmailError)}, func() {
			edited(root, input.TokenField(emails, draft, input.TokenFieldOptions{Placeholder: o.Placeholder}))
		})
		FieldGroup(o.Role, FieldGroupOptions{}, func() { edited(root, choice.Dropdown(o.Role, roles, role)) })
		send = primary(o.Send).Disabled(len(*emails) == 0 || bad)
	})
	kit.Click(send, sound.Send, func() {
		kit.Log("InviteForm", "send", "count", len(*emails))
	})
	return root, send
}

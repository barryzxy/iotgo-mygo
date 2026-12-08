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
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	// The draft is the token field's own: it lives as long as the view does,
	// which is how long the pointer stays good.
	draft := ""
	chips := ptrList(emails)
	// The chips are the caller's slice, so the error and Send follow the
	// signal mirroring it rather than a read taken as the view was made.
	bad := func() bool {
		return slices.ContainsFunc(chips.Get(), func(e string) bool { return !emailPattern.MatchString(e) })
	}
	root.Children(func() {
		ui.Field(o.Emails, func() {
			input.TokenField(emails, &draft, input.TokenFieldOptions{Placeholder: o.Placeholder})
		}).Style(s.Width(s.Fill)).Error(func() string { return when(bad(), o.EmailError) })
		FieldGroup(o.Role, FieldGroupOptions{}, func() { choice.Dropdown(o.Role, roles, role) })
		send = primary(o.Send).Disabled(func() bool { return len(chips.Get()) == 0 || bad() })
	})
	kit.Click(send, sound.Send, func() {
		kit.Log("InviteForm", "send", "count", len(*emails))
	})
	return root, send
}

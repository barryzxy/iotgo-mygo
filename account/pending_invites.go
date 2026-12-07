package account

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Invite is one pending team invitation; Resent marks a resend.
type Invite struct {
	ID, Email, Role, Sent string
	Resent                bool
}

// PendingInvitesOptions word the card; Label takes action and email.
type PendingInvitesOptions struct{ Title, Resend, Resent, Revoke, Empty, Label string }

// PendingInvites resends and revokes invites; cue Send, Delete.
func PendingInvites(invites *[]Invite, o PendingInvitesOptions) ui.Element {
	c := ui.Current()
	if invites == nil {
		panic("account: PendingInvites needs invites")
	}
	ids := make([]string, len(*invites))
	for i, inv := range *invites {
		if !validEmail(inv.Email) || inv.Role == "" || inv.Sent == "" {
			panic(fmt.Sprintf("account: PendingInvites %q needs an email, role and sent time", inv.ID))
		}
		ids[i] = inv.ID
	}
	unique("PendingInvites", ids)
	def(&o.Title, "Pending invites")
	def(&o.Resend, "Resend")
	def(&o.Resent, "Sent")
	def(&o.Revoke, "Revoke")
	def(&o.Empty, "No pending invites")
	def(&o.Label, "%s %s")
	t := c.Theme()
	root := card().Role(ui.RoleList)
	revoke := -1
	root.Children(func() {
		kit.CardHead("mail", o.Title, func() { kit.Chip(fmt.Sprint(len(*invites)), s.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			if len(*invites) == 0 {
				empty("mail-check", o.Empty)
			}
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, inv := range *invites {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(inv.ID)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).
					Transition(rowExit)
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					tile("mail", s.Palette.Accent, t.Space(9))
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(inv.Email).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(inv.Role).Style(s.FontSize(t.Rem(0.75)), s.MinWidth(0), s.SingleLine(true))
							dot()
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(inv.Sent).Style(s.FontSize(t.Rem(0.75)), s.MinWidth(0), s.SingleLine(true))
						})
					})
					done := inv.Resent
					text, mark := o.Resend, "rotate-cw"
					if done {
						text, mark = o.Resent, "check"
					}
					send := outline(fmt.Sprintf(o.Label, o.Resend, inv.Email), text, mark, s.Palette.Text).Disabled(done)
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if send.Clicked() && !done {
						(*invites)[i].Resent = true
						root.SetChanged()
						sound.Play(sound.Send)
						kit.Log("PendingInvites", "resent", "index", i)
					}
					cut := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Label, o.Revoke, inv.Email)).Size(t.Space(8), t.Space(8)).
						Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					cut.Background(cut.AnimateColor("bg", s.Palette.Danger.Alpha(0).Mix(s.Palette.Danger.Alpha(0.12), unit(cut.Hovered())), ui.Snappy))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					cut.TextColor(cut.AnimateColor("ink", t.TextMuted.Mix(t.Danger, unit(cut.Hovered())), ui.Snappy))
					cut.Children(func() { glyph("x", 16) })
					// TODO(mygo 1.0): this handler changes revoke, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					cut.OnClick(func() {
						revoke = i
					})
				})
			}
		})
	})
	if revoke >= 0 {
		*invites = slices.Delete(slices.Clone(*invites), revoke, revoke+1)
		root.SetChanged()
		sound.Play(sound.Delete)
		kit.Log("PendingInvites", "revoked", "count", len(*invites))
	}
	return root
}

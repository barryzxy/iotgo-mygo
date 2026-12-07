package social

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InviteOptions word the card; Label takes action, name.
type InviteOptions struct{ Title, Copy, Copied, Invite, Invited, Label string }

// Invite copies a link and invites contacts; cue Pop.
func Invite(link string, contacts []User, invited *map[string]bool, o InviteOptions) (root, copy ui.Element) {
	c := ui.Current()
	if link == "" || len(contacts) == 0 || invited == nil || *invited == nil {
		panic("social: Invite needs link, contacts, and state")
	}
	ids := make([]string, len(contacts))
	for i, user := range contacts {
		validUser("Invite", user)
		ids[i] = user.ID
	}
	unique("Invite", ids)
	def(&o.Title, "Invite people")
	def(&o.Copy, "Copy link")
	def(&o.Copied, "Copied")
	def(&o.Invite, "Invite")
	def(&o.Invited, "Invited")
	def(&o.Label, "%s %s")
	t := c.Theme()
	root = card().Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	copied := ui.Local(root, "copied", func() string { return "" })
	root.Children(func() {
		kit.CardHead("user-plus", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(3), t.Space(1), t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius), s.Background(s.Palette.
				Surface), s.TextColor(s.Palette.
				TextMuted)).Children(func() {
				glyph("link", 14)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(link).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.Text), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
			done := *copied == link
			label, mark := o.Copy, "copy"
			if done {
				label, mark = o.Copied, "check"
			}
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			copy = kit.Press(ui.ButtonBase().Label(label).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.NoShrink(true), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)))
			copy.Background(copy.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(copy.Hovered())).Mix(t.Success, unit(done)), ui.Snappy))
			copy.TextColor(s.Palette.AccentText)
			copy.Children(func() {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(done)
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(glyph(mark, 14), s.Transform{Scale: 0.5}, 0)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
			})
			if copy.Clicked() {
				c.WriteClipboard(link)
				*copied = link
				copy.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("Invite", "copied")
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, user := range contacts {
				c.Key(user.ID)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					avatar(user, t.Space(9))
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(user.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(user.Handle).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					})
					on := (*invited)[user.ID]
					text := o.Invite
					if on {
						text = o.Invited
					}
					b := follow(fmt.Sprintf(o.Label, text, user.Name), text, "send", on)
					// TODO(mygo 1.0): this handler changes (*invited)[user.ID], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						(*invited)[user.ID] = !on
						root.SetChanged()
						sound.Play(sound.Pop)
						kit.Log("Invite", "invited", "index", i, "on", !on)
					})
				})
			}
		})
	})
	return root, copy
}

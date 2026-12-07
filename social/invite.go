package social

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InviteOptions word the card; Label takes action, name.
type InviteOptions struct{ Title, Copy, Copied, Invite, Invited, Label string }

// Invite copies a link and invites contacts; cue Pop.
//
// // link is read as the card is made: a caller who swaps it
// // afterwards gets a card that keeps quoting the first link, and the copied
// // flag has no new link to fall out of, so the button stays
// // "Copied" until the card is made again.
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
	copied := ui.NewSignal[string]("")
	// done follows the signal instead of a bool read once, so the button turns from
	// "Copy link" into "Copied" when the link lands in the clipboard.
	done := func() bool { return copied.Get() == link }
	word := func() string {
		if done() {
			return o.Copied
		}
		return o.Copy
	}
	copyHovered := ui.NewSignal(false)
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
				ui.Text(link).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.Text), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
			copy = kit.Press(ui.ButtonBase().Label(word).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.NoShrink(true), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)))
			copy.OnHover(copyHovered.Set)
			copy.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Accent.Mix(t.AccentHover, unit(copyHovered.Get())).Mix(t.Success, unit(done()))
			}, ui.Snappy).Get))
			copy.Style(s.TextColor(s.Palette.AccentText))
			copy.Children(func() {
				// Show remounts the glyph as the link is copied, which is what keyed it
				// before: the check arrives instead of replacing in place.
				ui.Show(done, func() {
					kit.Arrive(glyph("check", 14), s.Transform{Scale: 0.5}, 0)
				}, func() {
					glyph("copy", 14)
				})
				ui.Text(word).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
			})
			copy.OnClick(func() {
				c.WriteClipboard(link)
				copied.Set(link)
				sound.Play(sound.Pop)
				kit.Log("Invite", "copied")
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, user := range contacts {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5)), s.Radius(t.Radius)).Key(user.ID)
				hovered := ui.NewSignal(false)
				row.OnHover(hovered.Set)
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(hovered.Get()))
				}, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					avatar(user, t.Space(9))
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(user.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(user.Handle).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					})
					// One signal per row mirrors that key of the host's map, so the pill
					// can follow it while the map stays the caller's.
					on := ptrMap(*invited, user.ID)
					b := follow(o.Label, user.Name, o.Invite, o.Invited, "send", on)
					b.OnClick(func() {
						on.Set(!on.Get())
						sound.Play(sound.Pop)
						kit.Log("Invite", "invited", "index", i, "on", on.Get())
					})
				})
			}
		})
	})
	return root, copy
}

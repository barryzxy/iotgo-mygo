package social

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FollowersOptions word the card; Label takes action, name.
type FollowersOptions struct{ Title, FollowBack, Following, FollowsYou, Label string }

// Followers follows back people in a list; cue Toggle.
func Followers(users []User, following *map[string]bool, o FollowersOptions) ui.Element {
	c := ui.Current()
	if len(users) == 0 || following == nil || *following == nil {
		panic("social: Followers needs users and state")
	}
	ids := make([]string, len(users))
	for i, user := range users {
		validUser("Followers", user)
		ids[i] = user.ID
	}
	unique("Followers", ids)
	def(&o.Title, "Followers")
	def(&o.FollowBack, "Follow back")
	def(&o.Following, "Following")
	def(&o.FollowsYou, "Follows you")
	def(&o.Label, "%s %s")
	t := c.Theme()
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("users", o.Title, func() { kit.Chip(number(len(users)), s.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, user := range users {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Key(user.ID)
				hovered := ui.NewSignal(false)
				row.OnHover(hovered.Set)
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(hovered.Get()))
				}, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					avatar(user, t.Space(10))
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(user.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(user.Handle).Style(s.FontSize(t.Rem(0.75)), s.MinWidth(0), s.SingleLine(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(o.FollowsYou).Style(s.FontSize(t.Rem(0.65)), s.FontWeight(s.Bold), s.NoShrink(true), s.Padding(0, t.Space(1.5)), s.Radius(t.Radius), s.Background(s.Palette.
								SurfaceHover), s.TextColor(s.Palette.
								TextMuted))
						})
					})
					// A map is not comparable, so it cannot be a signal's value; one key
					// of it can, and the write lands back in the host's map.
					on := ptrMap(*following, user.ID)
					b := follow(o.Label, user.Name, o.FollowBack, o.Following, "user-plus", on)
					b.OnClick(func() {
						on.Set(!on.Get())
						sound.Play(sound.Toggle)
						kit.Log("Followers", "following", "index", i, "on", on.Get())
					})
				})
			}
		})
	})
	return root
}

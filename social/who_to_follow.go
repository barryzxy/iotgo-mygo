package social

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WhoToFollowOptions word the card; Label takes action, name.
type WhoToFollowOptions struct{ Title, Follow, Following, Label string }

// WhoToFollow follows suggested people; cue Toggle.
func WhoToFollow(users []User, following *map[string]bool, o WhoToFollowOptions) ui.Element {
	c := ui.Current()
	if len(users) == 0 || following == nil || *following == nil {
		panic("social: WhoToFollow needs users and state")
	}
	ids := make([]string, len(users))
	for i, user := range users {
		validUser("WhoToFollow", user)
		ids[i] = user.ID
	}
	unique("WhoToFollow", ids)
	def(&o.Title, "Who to follow")
	def(&o.Follow, "Follow")
	def(&o.Following, "Following")
	def(&o.Label, "%s %s")
	t := c.Theme()
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("user-plus", o.Title, nil)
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
					// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(user.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(user.Handle).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						if user.Bio != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(user.Bio).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						}
					})
					// One signal per row mirrors that key of the host's map, so the pill
					// can follow it while the map stays the caller's.
					on := ptrMap(*following, user.ID)
					b := follow(o.Label, user.Name, o.Follow, o.Following, "user-plus", on)
					b.OnClick(func() {
						on.Set(!on.Get())
						sound.Play(sound.Toggle)
						kit.Log("WhoToFollow", "following", "index", i, "on", on.Get())
					})
				})
			}
		})
	})
	return root
}

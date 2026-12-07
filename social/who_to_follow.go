package social

import (
	"fmt"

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
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(user.ID)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy))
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
					on := (*following)[user.ID]
					text := o.Follow
					if on {
						text = o.Following
					}
					b := follow(fmt.Sprintf(o.Label, text, user.Name), text, "user-plus", on)
					// TODO(mygo 1.0): this handler changes (*following)[user.ID], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						(*following)[user.ID] = !on
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("WhoToFollow", "following", "index", i, "on", !on)
					})
				})
			}
		})
	})
	return root
}

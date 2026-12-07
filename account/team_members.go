package account

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Member is one team member; an Owner cannot be removed.
type Member struct {
	ID, Name, Email, Role string
	Owner                 bool
}

// TeamMembersOptions word the card; Label takes action and name.
type TeamMembersOptions struct{ Title, Remove, Empty, Label string }

// TeamMembers lists members with roles and remove; cue Delete.
func TeamMembers(members *[]Member, o TeamMembersOptions) ui.Element {
	c := ui.Current()
	if members == nil {
		panic("account: TeamMembers needs members")
	}
	ids := make([]string, len(*members))
	for i, m := range *members {
		if m.Name == "" || m.Email == "" || m.Role == "" {
			panic(fmt.Sprintf("account: TeamMembers %q needs a name, email and role", m.ID))
		}
		ids[i] = m.ID
	}
	unique("TeamMembers", ids)
	def(&o.Title, "Team")
	def(&o.Remove, "Remove")
	def(&o.Empty, "No team members yet")
	def(&o.Label, "%s %s")
	t := c.Theme()
	root := card().Role(ui.RoleList)
	remove := -1
	root.Children(func() {
		kit.CardHead("users", o.Title, func() { kit.Chip(fmt.Sprint(len(*members)), s.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			if len(*members) == 0 {
				empty("users", o.Empty)
			}
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, m := range *members {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(m.ID)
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
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					display.Avatar(m.Name, nil).Size(t.Space(9), t.Space(9)).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(m.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(m.Email).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					})
					ink := s.Palette.TextMuted
					if m.Owner {
						ink = s.Palette.Warning
					}
					kit.Chip(m.Role, ink)
					if m.Owner {
						return
					}
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Label, o.Remove, m.Name)).Size(t.Space(8), t.Space(8)).
						Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", s.Palette.Danger.Alpha(0).Mix(s.Palette.Danger.Alpha(0.12), unit(b.Hovered())), ui.Snappy))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Danger, unit(b.Hovered())), ui.Snappy))
					b.Children(func() { glyph("user-x", 16) })
					// TODO(mygo 1.0): this handler changes remove, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						remove = i
					})
				})
			}
		})
	})
	if remove >= 0 {
		*members = slices.Delete(slices.Clone(*members), remove, remove+1)
		root.SetChanged()
		sound.Play(sound.Delete)
		kit.Log("TeamMembers", "removed", "count", len(*members))
	}
	return root
}

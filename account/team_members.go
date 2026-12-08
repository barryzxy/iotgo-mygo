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
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	gen := listGen()
	root.Children(func() {
		// 整卡随 gen 重建：移除后计数、空态与列表一起刷新。
		ui.DynamicOn(gen.Get, func(int) {
			kit.CardHead("users", o.Title, func() { kit.Chip(fmt.Sprint(len(*members)), s.Palette.Accent) })
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
			list.Children(func() {
				if len(*members) == 0 {
					empty("users", o.Empty)
				}
				for i, m := range *members {
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), rowExit).Key(m.ID)
					rowHot := wireHover(row)
					row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
					}, ui.Snappy).Get))
					kit.Stagger(list, row, i).Children(func() {
						display.Avatar(m.Name, nil).Style(s.Width(t.Space(9)), s.Height(t.Space(9))).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							ui.Text(m.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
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
						b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Label, o.Remove, m.Name)).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).
							Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
						bHot := wireHover(b)
						b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Danger.Alpha(0).Mix(s.Palette.Danger.Alpha(0.12), unit(bHot.Get())) }, ui.Snappy).Get))
						b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Danger, unit(bHot.Get())) }, ui.Snappy).Get))
						b.Children(func() { glyph("user-x", 16) })
						b.OnClick(func() {
							id := m.ID
							*members = slices.DeleteFunc(slices.Clone(*members), func(x Member) bool { return x.ID == id })
							bumpList(gen)
							root.SetChanged()
							sound.Play(sound.Delete)
							kit.Log("TeamMembers", "removed", "count", len(*members))
						})
					})
				}
			})
		})
	})
	return root
}

package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProjectCardOptions word the card; Description and Due are optional.
type ProjectCardOptions struct{ Members, One, Icon, Description, Due string }

// ProjectCard shows name, members, and progress.
func ProjectCard(name string, members []string, value float64, o ProjectCardOptions) ui.Element {
	c := ui.Current()
	if name == "" || len(members) == 0 || value < 0 || value > 1 || !finite(value) {
		panic(fmt.Sprintf("project: ProjectCard %q needs members and progress in [0,1]", name))
	}
	unique("ProjectCard", members)
	def(&o.Members, "%d members")
	def(&o.One, "1 member")
	def(&o.Icon, "folder-kanban")
	t := ui.Untrack(c.Theme)
	ink := s.Palette.Accent
	if value == 1 {
		ink = s.Palette.Success
	}
	count := o.One
	if len(members) > 1 {
		count = fmt.Sprintf(o.Members, len(members))
	}
	root := kit.Lift(card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(3))))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Start)).Children(func() {
			tile(o.Icon, s.Palette.Accent)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(name).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Width(s.Fill))
				if o.Description != "" {
					kit.Muted(o.Description).Style(s.FontSize(t.Rem(0.75)), s.Wrap(true), s.Width(s.Fill))
				}
			})
			kit.Chip(fmt.Sprintf("%d%%", percent(value)), ink)
		})
		progress(value, ink)
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			display.AvatarGroup(members, display.AvatarGroupOptions{Max: 4})
			kit.Muted(count).Style(s.FontSize(t.Rem(0.7)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			if o.Due != "" {
				ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("calendar", 12)
					ui.Text(o.Due).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
				})
			}
		})
	})
	return root
}

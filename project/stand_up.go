package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StandUpPerson is one stand-up report; Blockers is optional.
type StandUpPerson struct {
	Name, Yesterday, Today, Blockers string
}

// StandUpOptions word the sections and status chips.
type StandUpOptions struct{ Yesterday, Today, Blockers, None, Blocked, OnTrack string }

// StandUp shows yesterday, today, and blockers per person.
func StandUp(people []StandUpPerson, o StandUpOptions) ui.Element {
	c := ui.Current()
	if len(people) == 0 {
		panic("project: StandUp needs people")
	}
	names := make([]string, len(people))
	for i, person := range people {
		if person.Yesterday == "" || person.Today == "" {
			panic(fmt.Sprintf("project: StandUp report for %q needs yesterday and today", person.Name))
		}
		names[i] = person.Name
	}
	unique("StandUp", names)
	def(&o.Yesterday, "Yesterday")
	def(&o.Today, "Today")
	def(&o.Blockers, "Blockers")
	def(&o.None, "No blockers")
	def(&o.Blocked, "Blocked")
	def(&o.OnTrack, "On track")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	// 卡片各自的 Stagger 只有在父列已经布局后插入时才放得出来（装配那一轮
	// 列还没盒子）；给根再挂一条入场，整组进门时就不至于一动不动。
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		for i, person := range people {
			report := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3))).Key(person.Name)
			kit.Stagger(root, report, i).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
					display.Avatar(person.Name, nil).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.FontSize(t.Rem(0.65)))
					ui.Text(person.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					if person.Blockers != "" {
						kit.Chip(o.Blocked, s.Palette.Danger)
					} else {
						kit.Chip(o.OnTrack, s.Palette.Success)
					}
				})
				section := func(mark, label, text string, ink s.Color, alert bool) {
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius))
					if alert {
						row.Style(s.Background(s.Palette.Danger.Alpha(0.08)))
					}
					row.Children(func() {
						glyph(mark, 14).Style(s.TextColor(ink))
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							kit.Muted(label).Style(s.FontSize(t.Rem(0.65)), s.FontWeight(s.Bold))
							ui.Text(text).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill))
						})
					})
				}
				section("history", o.Yesterday, person.Yesterday, s.Palette.TextMuted, false)
				section("calendar-check", o.Today, person.Today, s.Palette.Accent, false)
				if person.Blockers != "" {
					section("octagon-alert", o.Blockers, person.Blockers, s.Palette.Danger, true)
				} else {
					ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, t.Space(2)), s.TextColor(s.Palette.Success)).Children(func() {
						glyph("circle-check", 14)
						ui.Text(o.None).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					})
				}
			})
		}
	})
	return root
}

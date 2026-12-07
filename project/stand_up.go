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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, person := range people {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(person.Name)
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			report := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3)))
			kit.Stagger(root, report, i).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					display.Avatar(person.Name, nil).Size(t.Space(8), t.Space(8)).Style(s.FontSize(t.Rem(0.65)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(person.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					if person.Blockers != "" {
						kit.Chip(o.Blocked, s.Palette.Danger)
					} else {
						kit.Chip(o.OnTrack, s.Palette.Success)
					}
				})
				section := func(mark, label, text string, ink s.Color, alert bool) {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius))
					if alert {
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						row.Background(s.Palette.Danger.Alpha(0.08))
					}
					row.Children(func() {
						glyph(mark, 14).Style(s.TextColor(ink))
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(label).Style(s.FontSize(t.Rem(0.65)), s.FontWeight(s.Bold))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(text).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill))
						})
					})
				}
				section("history", o.Yesterday, person.Yesterday, s.Palette.TextMuted, false)
				section("calendar-check", o.Today, person.Today, s.Palette.Accent, false)
				if person.Blockers != "" {
					section("octagon-alert", o.Blockers, person.Blockers, s.Palette.Danger, true)
				} else {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, t.Space(2)), s.TextColor(s.Palette.Success)).Children(func() {
						glyph("circle-check", 14)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(o.None).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					})
				}
			})
		}
	})
	return root
}

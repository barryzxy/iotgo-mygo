package mail

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PriorityInboxOptions word the sections.
type PriorityInboxOptions struct{ Important, Other, Empty string }

// PriorityInbox groups important and other messages.
func PriorityInbox(important, other []Mail, o PriorityInboxOptions) ui.Element {
	c := ui.Current()
	def(&o.Important, "Important")
	def(&o.Other, "Other")
	def(&o.Empty, "Nothing here")
	var ids []string
	for _, m := range append(append([]Mail{}, important...), other...) {
		validMail("PriorityInbox", m)
		ids = append(ids, m.ID)
	}
	unique("PriorityInbox", ids)
	t := c.Theme()
	root := card()
	root.Children(func() {
		groups := []struct {
			title, mark string
			ink         s.Color
			mails       []Mail
		}{{o.Important, "star", s.Palette.Warning, important}, {o.Other, "inbox", s.Palette.TextMuted, other}}
		for g, group := range groups {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(g)
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			section := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1.5)))
			if g == 0 {
				// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
				section.BorderWidth(0, 0, 1, 0).BorderColor(s.Palette.Border)
			}
			section.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(1.5))).Children(func() {
					// TODO(mygo 1.0): .TextColor(group.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					glyph(group.mark, 14).Style(s.TextColor(group.ink))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(group.title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					kit.Chip(fmt.Sprint(len(group.mails)), group.ink)
				})
				if len(group.mails) == 0 {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.Padding(t.Space(1.5), t.Space(2.5)))
				}
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)))
				list.Children(func() {
					for i, m := range group.mails {
						c.Key(m.ID)
						// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						line := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius))
						kit.Stagger(list, line, i).Children(func() { mailFace(m) })
					}
				})
			})
		}
	})
	return root
}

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
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		groups := []struct {
			title, mark string
			ink         s.Color
			mails       []Mail
		}{{o.Important, "star", s.Palette.Warning, important}, {o.Other, "inbox", s.Palette.TextMuted, other}}
		for g, group := range groups {
			section := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1.5))).Key(g)
			if g == 0 {
				section.Style(s.BorderWidth(0, 0, 1, 0)).Style(s.BorderColor(s.Palette.Border))
			}
			section.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(1.5))).Children(func() {
					glyph(group.mark, 14).Style(s.TextColor(group.ink))
					ui.Text(group.title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					kit.Chip(fmt.Sprint(len(group.mails)), group.ink)
				})
				if len(group.mails) == 0 {
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.Padding(t.Space(1.5), t.Space(2.5)))
				}
				list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)))
				list.Children(func() {
					for i, m := range group.mails {
						line := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius)).Key(m.ID)
						kit.Stagger(list, line, i).Children(func() { mailFace(m) })
					}
				})
			})
		}
	})
	return root
}

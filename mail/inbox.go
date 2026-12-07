package mail

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InboxOptions word the card; Unread formats the count.
type InboxOptions struct{ Title, Unread, Empty string }

// Inbox lists mail, unread bold; cue Select.
func Inbox(mails []Mail, selected *string, o InboxOptions) ui.Element {
	c := ui.Current()
	if selected == nil {
		panic("mail: Inbox needs selection")
	}
	def(&o.Title, "Inbox")
	def(&o.Unread, "%d unread")
	def(&o.Empty, "No mail here")
	ids := make([]string, len(mails))
	unread := 0
	for i, m := range mails {
		validMail("Inbox", m)
		ids[i] = m.ID
		if m.Unread {
			unread++
		}
	}
	unique("Inbox", ids)
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("inbox", o.Title, func() {
			if unread > 0 {
				kit.Chip(fmt.Sprintf(o.Unread, unread), s.Palette.Accent)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5))).Role(ui.RoleList)
		list.Children(func() {
			if len(mails) == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("mail-open", 16)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			}
			for i, m := range mails {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(m.ID)
				r := row(m.Subject, *selected == m.ID).Role(ui.RoleRow)
				kit.Stagger(list, r, i).Children(func() { mailFace(m) })
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if r.Clicked() && *selected != m.ID {
					*selected = m.ID
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Inbox", "selected", "index", i)
				}
			}
		})
	})
	return root
}

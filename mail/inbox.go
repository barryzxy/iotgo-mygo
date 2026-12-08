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
	t := ui.Untrack(c.Theme)
	// sel mirrors *selected: rows read it in their bindings, so a selection the
	// host moves shows without the view running again.
	sel := ptrString(selected)
	root := card()
	root.Children(func() {
		kit.CardHead("inbox", o.Title, func() {
			if unread > 0 {
				kit.Chip(fmt.Sprintf(o.Unread, unread), s.Palette.Accent)
			}
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5))).Role(ui.RoleList)
		list.Children(func() {
			if len(mails) == 0 {
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("mail-open", 16)
					ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			}
			for i, m := range mails {
				on := func() bool { return sel.Get() == m.ID }
				r := row(m.Subject, on).Role(ui.RoleRow).Key(m.ID)
				kit.Stagger(list, r, i).Children(func() { mailFace(m) })
				kit.Click(r, sound.Select, func() {
					if on() {
						return
					}
					sel.Set(m.ID)
					root.SetChanged()
					kit.Log("Inbox", "selected", "index", i)
				})
			}
		})
	})
	return root
}

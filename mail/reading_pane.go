package mail

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReadingPane shows selected mail beside the list.
func ReadingPane(mails []Mail, selected *string) ui.Element {
	c := ui.Current()
	if len(mails) == 0 || selected == nil {
		panic("mail: ReadingPane needs messages and selection")
	}
	ids := make([]string, len(mails))
	var current Mail
	found := false
	for i, m := range mails {
		validMail("ReadingPane", m)
		ids[i] = m.ID
		if m.ID == *selected {
			current, found = m, true
		}
	}
	unique("ReadingPane", ids)
	if !found || current.Body == "" {
		panic(fmt.Sprintf("mail: ReadingPane selection %q needs a message with a body", *selected))
	}
	t := c.Theme()
	root := card().Style(s.Direction(s.Horizontal), s.Align(s.Stretch))
	root.Children(func() {
		list := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 1, 0, 0)).Role(ui.RoleList)
		list.Children(func() {
			for i, m := range mails {
				r := row(m.Subject, m.ID == *selected).Role(ui.RoleRow).Key(m.ID)
				kit.Stagger(list, r, i).Children(func() { mailFace(m) })
				r.OnClick(func() {
					if *selected != m.ID {
						*selected = m.ID
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("ReadingPane", "selected", "index", i)
					}
				})
			}
		})
		ui.Column().Style(s.Grow(1.4), s.Basis(0), s.MinWidth(0), s.Padding(t.Space(3))).Children(func() {
			pane := ui.Column().Key(current.ID).Style(s.Width(s.Fill), s.Gap(t.Space(2.5))).Transition(kit.Enter)
			pane.Children(func() {
				ui.Text(current.Subject).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.Width(s.Fill))
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					avatar(current.Sender, 8)
					ui.Text(current.Sender).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					kit.Muted(current.Time).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true))
				})
				ui.Text(current.Body).Style(s.FontSize(t.Rem(0.82)), s.Width(s.Fill), s.TextColor(t.Text.Mix(t.TextMuted, 0.25)))
			})
		})
	})
	return root
}

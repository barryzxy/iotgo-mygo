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
	byID := make(map[string]Mail, len(mails))
	for i, m := range mails {
		validMail("ReadingPane", m)
		ids[i] = m.ID
		byID[m.ID] = m
	}
	unique("ReadingPane", ids)
	// The opening selection is checked here, where a bad call is a caller's
	// mistake; later ones are followed by the binding below.
	if first, ok := byID[*selected]; !ok || first.Body == "" {
		panic(fmt.Sprintf("mail: ReadingPane selection %q needs a message with a body", *selected))
	}
	t := ui.Untrack(c.Theme)
	sel := ptrString(selected)
	root := card().Style(s.Direction(s.Horizontal), s.Align(s.Stretch))
	root.Children(func() {
		list := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 1, 0, 0)).Role(ui.RoleList)
		list.Children(func() {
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
					kit.Log("ReadingPane", "selected", "index", i)
				})
			}
		})
		ui.Column().Style(s.Grow(1.4), s.Basis(0), s.MinWidth(0), s.Padding(t.Space(3))).Children(func() {
			// The pane is the whole body of one message, so a new selection
			// replaces it rather than recolours it; kit.Enter fades the new one
			// in, as an element keyed on the message is how 1.0 swaps it.
			ui.Dynamic(func() {
				m, ok := byID[sel.Get()]
				if !ok {
					return
				}
				pane := ui.Column().Key(m.ID).Style(s.Width(s.Fill), s.Gap(t.Space(2.5))).Style(kit.Enter)
				pane.Children(func() {
					ui.Text(m.Subject).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.Width(s.Fill))
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						avatar(m.Sender, 8)
						ui.Text(m.Sender).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						kit.Muted(m.Time).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true))
					})
					ui.Text(m.Body).Style(s.FontSize(t.Rem(0.82)), s.Width(s.Fill), s.TextColor(t.Text.Mix(t.TextMuted, 0.25)))
				})
			})
		})
	})
	return root
}

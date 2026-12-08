package mail

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SavedReply is one reusable message template.
type SavedReply struct {
	ID, Title, Body string
}

// MessageTemplatesOptions word the card.
type MessageTemplatesOptions struct{ Title string }

// MessageTemplates selects saved replies; cue Select.
func MessageTemplates(replies []SavedReply, selected *int, o MessageTemplatesOptions) ui.Element {
	c := ui.Current()
	if len(replies) == 0 || selected == nil || *selected < -1 || *selected >= len(replies) {
		panic("mail: MessageTemplates needs replies and a selection in range")
	}
	ids := make([]string, len(replies))
	for i, r := range replies {
		if r.Title == "" || r.Body == "" {
			panic(fmt.Sprintf("mail: MessageTemplates reply %q needs a title and body", r.ID))
		}
		ids[i] = r.ID
	}
	unique("MessageTemplates", ids)
	def(&o.Title, "Saved replies")
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("reply", o.Title, func() { kit.Chip(fmt.Sprint(len(replies)), s.Palette.TextMuted) })
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(2)))
		list.Children(func() {
			for i, reply := range replies {

				on := *selected == i
				b := row(reply.Title, on)
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get)).Key(reply.ID)

				kit.Stagger(list, b, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Start)).Children(func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.75))).Children(func() {
							ui.Text(reply.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							kit.Muted(reply.Body).Style(s.FontSize(t.Rem(0.75)), s.Wrap(true), s.Width(s.Fill))
						})
						c.Key(on)
						if on {
							badge := ui.Box().Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
							kit.Arrive(badge, s.Transform{Scale: 0.4}, 0).Children(func() { glyph("check", 12) })
						}
					})
				})
				b.OnClick(func() {
					if !on {
						*selected = i
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("MessageTemplates", "selected", "index", i)
					}
				})
			}
		})
	})
	return root
}

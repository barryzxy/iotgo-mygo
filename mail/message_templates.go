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
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(2)))
		list.Children(func() {
			for i, reply := range replies {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(reply.ID)
				on := *selected == i
				b := row(reply.Title, on)
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
				kit.Stagger(list, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Start)).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.75))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(reply.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(reply.Body).Style(s.FontSize(t.Rem(0.75)), s.Wrap(true), s.Width(s.Fill))
						})
						c.Key(on)
						// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
						if on {
							badge := ui.Box().Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
							// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
							kit.Arrive(badge, s.Transform{Scale: 0.4}, 0).Children(func() { glyph("check", 12) })
						}
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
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

package mail

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThreadMessage is one message in a mail thread.
type ThreadMessage struct {
	ID, Sender, Body, Time string
}

// MailThread toggles collapsed messages; the last starts open; cue Toggle.
func MailThread(messages []ThreadMessage, open *map[string]bool) ui.Element {
	c := ui.Current()
	if len(messages) == 0 || open == nil || *open == nil {
		panic("mail: MailThread needs messages and state")
	}
	ids := make([]string, len(messages))
	for i, m := range messages {
		if m.Sender == "" || m.Body == "" || m.Time == "" {
			panic(fmt.Sprintf("mail: MailThread message %q needs sender, body, and time", m.ID))
		}
		ids[i] = m.ID
	}
	unique("MailThread", ids)
	t := c.Theme()
	root := card()
	root.Children(func() {
		for i, m := range messages {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(m.ID)
			expanded, set := (*open)[m.ID]
			if !set && i == len(messages)-1 {
				expanded = true
			}
			item := ui.Column().Style(s.Width(s.Fill))
			if i < len(messages)-1 {
				// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
				item.Style(s.BorderWidth(0, 0, 1, 0)).Style(s.BorderColor(s.Palette.Border))
			}
			kit.Stagger(root, item, i).Children(func() {
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				header := kit.Press(ui.ButtonBase().Label(m.Sender).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(2.5), t.Space(3))).Checked(expanded))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				header.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(header.Hovered())) }, ui.Snappy).Get))
				header.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
						avatar(m.Sender, 8)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(m.Sender).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(m.Time).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true))
					})
				})
				// TODO(mygo 1.0): this handler changes (*open)[m.ID], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				header.OnClick(func() {
					(*open)[m.ID] = !expanded
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("MailThread", "toggled", "index", i, "open", (*open)[m.ID])
				})
				layout.Collapse(expanded, func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(m.Body).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.Padding(0, t.Space(3), t.Space(3), t.Space(13.5)))
				})
			})
		}
	})
	return root
}

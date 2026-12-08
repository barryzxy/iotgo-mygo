package mail

import (
	"fmt"
	"maps"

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
	t := ui.Untrack(c.Theme)
	// state mirrors *open; a toggle sets a fresh map, as a write through the one
	// the signal holds would be invisible to it.
	state := ptrMap(open, "thread")
	root := card()
	last := len(messages) - 1
	root.Children(func() {
		for i, m := range messages {
			// The last message starts open when the host left it unset, which
			// is what the old per-frame map write did.
			expanded := func() bool {
				if set, ok := state.Get()[m.ID]; ok {
					return set
				}
				return i == last
			}
			item := ui.Column().Style(s.Width(s.Fill))
			if i < len(messages)-1 {
				item.Style(s.BorderWidth(0, 0, 1, 0)).Style(s.BorderColor(s.Palette.Border))
			}
			kit.Stagger(root, item, i).Key(m.ID).Children(func() {
				header := kit.Press(ui.ButtonBase().Label(m.Sender).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(2.5), t.Space(3))).Checked(expanded))
				headerHot := kit.Hover(header)

				header.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(headerHot.Get())) }, ui.Snappy).Get))
				header.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
						avatar(m.Sender, 8)
						ui.Text(m.Sender).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						kit.Muted(m.Time).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true))
					})
				})
				kit.Click(header, sound.Toggle, func() {
					next := maps.Clone(state.Peek())
					if next == nil {
						next = map[string]bool{}
					}
					next[m.ID] = !expanded()
					state.Set(next)
					root.SetChanged()
					kit.Log("MailThread", "toggled", "index", i, "open", next[m.ID])
				})
				layout.Collapse(expanded, func() {
					ui.Text(m.Body).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.Padding(0, t.Space(3), t.Space(3), t.Space(13.5)))
				})
			})
		}
	})
	return root
}

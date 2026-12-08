package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Change is one changelog entry; Who, From, To optional.
type Change struct {
	Who, Text, Time, From, To string
}

// ChangesOptions word the card.
type ChangesOptions struct{ Title, Empty string }

// Changes shows a task changelog on a rail.
func Changes(entries []Change, o ChangesOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "History")
	def(&o.Empty, "No changes yet")
	for i, entry := range entries {
		if entry.Text == "" || entry.Time == "" || (entry.From == "") != (entry.To == "") {
			panic(fmt.Sprintf("project: Changes %q entry %d needs text, time, and both or neither of from and to", o.Title, i))
		}
	}
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		kit.CardHead("history", o.Title, func() { kit.Chip(fmt.Sprint(len(entries)), s.Palette.TextMuted) })
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(3)))
		list.Children(func() {
			if len(entries) == 0 {
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("history", 16)
					ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			}
			for i, entry := range entries {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Stretch)).Key(i)
				kit.Stagger(list, row, i).Children(func() {
					ui.Column().Style(s.Width(t.Space(7)), s.NoShrink(true), s.Align(s.Center)).Children(func() {
						if entry.Who != "" {
							display.Avatar(entry.Who, nil).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.FontSize(t.Rem(0.55)))
						} else {
							ui.Box().Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
								ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.Radius(999), s.Background(s.Palette.Accent))
							})
						}
						if i < len(entries)-1 {
							ui.Box().Style(s.Width(1), s.Grow(1), s.MinHeight(t.Space(2)), s.Background(s.Palette.Border))
						}
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1)), s.Padding(t.Space(1), 0, t.Space(3), 0)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Start)).Children(func() {
							ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Wrap(true), s.Gap(t.Space(1))).Children(func() {
								if entry.Who != "" {
									ui.Text(entry.Who).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
								}
								ui.Text(entry.Text).Style(s.FontSize(t.Rem(0.8)), s.TextColor(t.Text.Mix(t.TextMuted, 0.4)), s.MinWidth(0))
							})
							kit.Muted(entry.Time).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
						})
						if entry.From != "" {
							ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
								tag(entry.From, s.Palette.TextMuted)
								glyph("arrow-right", 12).Style(s.TextColor(s.Palette.TextMuted))
								tag(entry.To, s.Palette.Accent)
							})
						}
					})
				})
			}
		})
	})
	return root
}

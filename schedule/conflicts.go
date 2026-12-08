package schedule

import (
	"fmt"
	"sort"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConflictsOptions word the list; Clear shows when none overlap.
type ConflictsOptions struct{ Title, Format, One, Clear, With string }

// Conflicts flags overlapping events.
func Conflicts(events []Event, o ConflictsOptions) ui.Element {
	c := ui.Current()
	if len(events) == 0 {
		panic("schedule: Conflicts needs events")
	}
	validEvents("Conflicts", events)
	def(&o.Title, "Conflicts")
	def(&o.Format, "%d conflicts")
	def(&o.One, "1 conflict")
	def(&o.Clear, "No conflicts")
	def(&o.With, "Overlaps %s")
	t := ui.Untrack(c.Theme)
	list := append([]Event(nil), events...)
	sort.SliceStable(list, func(i, j int) bool { return list[i].Start.Before(list[j].Start) })
	count := 0
	with := map[string]string{}
	for i, a := range list {
		for j := i + 1; j < len(list); j++ {
			b := list[j]
			if a.Start.Before(b.End) && b.Start.Before(a.End) {
				count++
				if with[a.ID] == "" {
					with[a.ID] = b.Title
				}
				if with[b.ID] == "" {
					with[b.ID] = a.Title
				}
			}
		}
	}
	root := card()
	root.Children(func() {
		kit.CardHead("triangle-alert", o.Title, func() {
			text, ink := o.Clear, s.Palette.Success
			if count > 0 {
				text, ink = fmt.Sprintf(o.Format, count), s.Palette.Danger
				if count == 1 {
					text = o.One
				}
			}
			kit.Chip(text, ink)
		})
		body := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(2)))
		body.Children(func() {
			for i, e := range list {
				clash := with[e.ID] != ""
				ink := inks(t)[e.Tint]
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch), s.Padding(t.Space(2)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(t.Border.Mix(t.Danger, unit(clash))), s.Background(s.Palette.
					Danger.Alpha(0.06*unit(clash)))).Key(e.ID)
				kit.Stagger(body, row, i).Children(func() {
					ui.Box().Style(s.Width(t.Space(0.75)), s.NoShrink(true), s.Radius(999), s.Background(ink))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Text(e.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
						meta("clock", eventText(e, e.Start.Location()))
						if clash {
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(s.Palette.Danger)).Children(func() {
								glyph("triangle-alert", 12)
								ui.Textf(o.With, with[e.ID]).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							})
						}
					})
				})
			}
		})
	})
	return root
}

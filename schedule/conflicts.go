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
	t := c.Theme()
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
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		body := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(2)))
		body.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, e := range list {
				clash := with[e.ID] != ""
				ink := inks(t)[e.Tint]
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(e.ID)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Border(t.Border.Mix(t.Danger, unit(clash))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(s.Palette.Danger.Alpha(0.06 * unit(clash))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch), s.Padding(t.Space(2)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(t.Border.Mix(t.Danger, unit(clash))), s.Background(s.Palette.
					Danger.Alpha(0.06*unit(clash))))
				kit.Stagger(body, row, i).Children(func() {
					// TODO(mygo 1.0): .Width(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Width(t.Space(0.75)), s.NoShrink(true), s.Radius(999), s.Background(ink))
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(e.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
						meta("clock", eventText(e, e.Start.Location()))
						if clash {
							// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(s.Palette.Danger)).Children(func() {
								glyph("triangle-alert", 12)
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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

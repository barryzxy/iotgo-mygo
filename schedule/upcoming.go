package schedule

import (
	"fmt"
	"sort"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UpcomingOptions word the list.
type UpcomingOptions struct{ Title, DayFormat, Empty string }

// Upcoming shows the next events, grouped by day.
func Upcoming(events []Event, o UpcomingOptions) ui.Element {
	c := ui.Current()
	validEvents("Upcoming", events)
	def(&o.Title, "Upcoming")
	def(&o.DayFormat, "Monday, Jan 2")
	def(&o.Empty, "Nothing scheduled")
	t := c.Theme()
	list := append([]Event(nil), events...)
	sort.SliceStable(list, func(i, j int) bool { return list[i].Start.Before(list[j].Start) })
	root := card()
	root.Children(func() {
		kit.CardHead("calendar-clock", o.Title, func() { kit.Chip(fmt.Sprint(len(list)), s.Palette.Accent) })
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		body := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0, t.Space(2), 0))
		body.Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(list) == 0 {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("empty")
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				empty := ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(t.Space(6)), s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(empty, s.Transform{Y: t.Space(1)}, 0).Children(func() {
					ui.Icon(icon.Must("calendar-x")).Size(24, 24)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.85)))
				})
				return
			}
			// One zone, the earliest event's, for days and times.
			loc := list[0].Start.Location()
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i := 0; i < len(list); {
				first := list[i].Start.In(loc)
				end := i + 1
				for end < len(list) && sameDate(list[end].Start, first) {
					end++
				}
				lo, hi := i, end
				c.Key(first.Format("2006-01-02"))
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(first.Format(o.DayFormat)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Padding(t.Space(2), t.Space(3), t.Space(1), t.Space(3)))
					// Rows share a parent only with rows.
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						for k, e := range list[lo:hi] {
							c.Key(e.ID)
							upcomingRow(body, e, loc, lo+k)
						}
					})
				})
				i = end
			}
		})
	})
	return root
}

// upcomingRow is one timed event line.
func upcomingRow(list ui.Element, e Event, loc *time.Location, i int) {
	c := ui.Current()
	t := c.Theme()
	ink := inks(t)[e.Tint]
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(3)))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	row.Background(row.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.6*unit(row.Hovered())), ui.Snappy))
	kit.Stagger(list, row, i).Children(func() {
		// TODO(mygo 1.0): .Width(t.Space(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(t.Space(12)), s.NoShrink(true)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(e.Start.In(loc).Format("15:04")).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(e.End.In(loc).Format("15:04")).Style(s.FontSize(t.Rem(0.7)))
		})
		// TODO(mygo 1.0): .Width(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(t.Space(0.75)), s.NoShrink(true), s.Radius(999), s.Background(ink))
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(e.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
			if e.Place != "" {
				meta("map-pin", e.Place)
			}
		})
	})
}

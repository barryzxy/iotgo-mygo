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
	t := ui.Untrack(c.Theme)
	list := append([]Event(nil), events...)
	sort.SliceStable(list, func(i, j int) bool { return list[i].Start.Before(list[j].Start) })
	root := card()
	root.Children(func() {
		kit.CardHead("calendar-clock", o.Title, func() { kit.Chip(fmt.Sprint(len(list)), s.Palette.Accent) })
		body := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0, t.Space(2), 0))
		body.Children(func() {
			if len(list) == 0 {
				empty := ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(t.Space(6)), s.TextColor(s.Palette.TextMuted)).Key("empty")
				kit.Arrive(empty, s.Transform{Y: t.Space(1)}, 0).Children(func() {
					ui.Icon(icon.Must("calendar-x")).Style(s.Width(24), s.Height(24))
					ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.85)))
				})
				return
			}
			// One zone, the earliest event's, for days and times.
			loc := list[0].Start.Location()
			for i := 0; i < len(list); {
				first := list[i].Start.In(loc)
				end := i + 1
				for end < len(list) && sameDate(list[end].Start, first) {
					end++
				}
				lo, hi := i, end
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					kit.Muted(first.Format(o.DayFormat)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Padding(t.Space(2), t.Space(3), t.Space(1), t.Space(3)))
					// Rows share a parent only with rows.
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						for k, e := range list[lo:hi] {
							upcomingRow(body, e, loc, lo+k)
						}
					})
				}).Key(first.Format("2006-01-02"))
				i = end
			}
		})
	})
	return root
}

// upcomingRow is one timed event line.
func upcomingRow(list ui.Element, e Event, loc *time.Location, i int) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ink := inks(t)[e.Tint]
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(3)))
	hovered := hover(row)
	row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return s.Palette.SurfaceHover.Alpha(0.6 * unit(hovered()))
	}, ui.Snappy).Get))
	kit.Stagger(list, row, i).Children(func() {
		ui.Column().Style(s.Width(t.Space(12)), s.NoShrink(true)).Children(func() {
			kit.Numeric(e.Start.In(loc).Format("15:04")).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold))
			kit.Muted(e.End.In(loc).Format("15:04")).Style(s.FontSize(t.Rem(0.7)))
		})
		ui.Box().Style(s.Width(t.Space(0.75)), s.NoShrink(true), s.Radius(999), s.Background(ink))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(e.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
			if e.Place != "" {
				meta("map-pin", e.Place)
			}
		})
	})
}

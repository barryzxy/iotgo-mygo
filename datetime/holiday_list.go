package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Holiday is a named date.
type Holiday struct {
	Name string
	Date time.Time
}

// HolidayListOptions tune a HolidayList.
type HolidayListOptions struct {
	// Today marks the row dated today.
	Today string
}

// HolidayList lists dated rows; today's row is marked.
func HolidayList(label string, holidays []Holiday, o HolidayListOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(holidays) == 0 {
		panic("datetime: HolidayList needs a label and holidays")
	}
	for i, h := range holidays {
		if h.Name == "" || h.Date.IsZero() {
			panic(fmt.Sprintf("datetime: HolidayList row %d needs a name and a date", i))
		}
	}
	def(&o.Today, "Today")
	t := ui.Untrack(c.Theme)
	loc := locale()
	// 「今天」只在午夜改口：等到明天零点再重算一遍。
	at := waking(func(now time.Time) time.Duration { return tomorrow(now).Sub(now) })
	weekdays := i18n.Weekdays(loc, i18n.Abbreviated, true)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Label(label)
	return root.Children(func() {
		for i, h := range holidays {
			n := func() int { return days(at.Get(), h.Date) }
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)).Key(i)
			// 底色与字色都读「还差几天」：过了午夜，今天那行和过去那行自己换装。
			row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				if n() == 0 {
					return s.Palette.Accent.Alpha(0.12)
				}
				return s.Palette.Accent.Alpha(0)
			}, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
				if n() < 0 {
					return s.Palette.TextMuted
				}
				return s.Palette.Text
			}, ui.Snappy).Get))
			kit.Arrive(row, s.Transform{Y: 4}, time.Duration(min(i, 10))*30*time.Millisecond).Children(func() {
				kit.Numeric(i18n.FormatDate(loc, h.Date, i18n.DateOptions{Skeleton: "MMMd"})).Style(s.FontWeight(s.Bold), s.MinWidth(t.Space(16)))
				ui.Text(h.Name).Style(s.Grow(1))
				ui.Show(func() bool { return n() == 0 }, func() {
					display.Badge(o.Today, display.BadgeOptions{Variant: display.BadgeAccent})
				})
				kit.Muted(weekdays[h.Date.Weekday()])
			})
		}
	})
}

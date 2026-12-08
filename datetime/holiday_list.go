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
	t := c.Theme()
	loc := locale()
	now := c.Now()
	c.After(tomorrow(now).Sub(now))
	weekdays := i18n.Weekdays(loc, i18n.Abbreviated, true)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Label(label)
	return root.Children(func() {
		for i, h := range holidays {
			n := days(now, h.Date)
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)).Key(i)
			bg, fg := s.Palette.Accent.Alpha(0), s.Palette.Text
			switch {
			case n == 0:
				bg = s.Palette.Accent.Alpha(0.12)
			case n < 0:
				fg = s.Palette.TextMuted
			}
			row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get))
			kit.Arrive(row, s.Transform{Y: 4}, time.Duration(min(i, 10))*30*time.Millisecond).Children(func() {
				kit.Numeric(i18n.FormatDate(loc, h.Date, i18n.DateOptions{Skeleton: "MMMd"})).Style(s.FontWeight(s.Bold), s.MinWidth(t.Space(16)))
				ui.Text(h.Name).Style(s.Grow(1))
				if n == 0 {
					display.Badge(o.Today, display.BadgeOptions{Variant: display.BadgeAccent})
				}
				kit.Muted(weekdays[h.Date.Weekday()])
			})
		}
	})
}

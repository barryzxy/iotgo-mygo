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
	// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
	c.After(tomorrow(now).Sub(now))
	weekdays := i18n.Weekdays(loc, i18n.Abbreviated, true)
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Label(label)
	return root.Children(func() {
		for i, h := range holidays {
			n := days(now, h.Date)
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius))
			bg, fg := s.Palette.Accent.Alpha(0), s.Palette.Text
			switch {
			case n == 0:
				bg = s.Palette.Accent.Alpha(0.12)
			case n < 0:
				fg = s.Palette.TextMuted
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			row.Background(row.AnimateColor("bg", bg, ui.Snappy)).TextColor(row.AnimateColor("fg", fg, ui.Snappy))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{Y: 4}, time.Duration(min(i, 10))*30*time.Millisecond).Children(func() {
				// TODO(mygo 1.0): .MinWidth(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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

// Package datetime holds date, time and clock components.
package datetime

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// locale is the locale MyGo's own calendar formats with.
func locale() string {
	c := ui.Current()
	// Region 在 1.0 是 Reader：装配期 Peek 一次，再问它格式化用的 locale。
	return c.Region().Peek().FormatLocale(c.Locale())
}

// sameDay reports whether a and b share a calendar day.
func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// monthOf is the first day of t's month, at midnight.
func monthOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

// onDay keeps clock's time of day on day's date.
func onDay(day, clock time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), clock.Hour(), clock.Minute(), clock.Second(),
		clock.Nanosecond(), clock.Location())
}

// addMonths moves t n months, clamping to the last day.
func addMonths(t time.Time, n int) time.Time {
	first := time.Date(t.Year(), t.Month()+time.Month(n), 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(t.Day(), last)-1)
}

// yes asks a look field, counting a nil one as no.
func yes(f func() bool) bool { return f != nil && f() }

// monthIndex numbers months so later months sort higher.
func monthIndex(t time.Time) int { return t.Year()*12 + int(t.Month()) }

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// def sets an empty copy field to its English default.
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// dayBefore reports whether a's day comes before b's.
func dayBefore(a, b time.Time) bool { return !sameDay(a, b) && a.Before(b) }

// withYearMonth moves t to y and mo, clamping the day.
func withYearMonth(t time.Time, y int, mo time.Month) time.Time {
	first := time.Date(y, mo, 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	return first.AddDate(0, 0, min(t.Day(), first.AddDate(0, 1, -1).Day())-1)
}

// days counts calendar days from a to b.
func days(a, b time.Time) int {
	ay, am, ad := a.Date()
	by, bm, bd := b.In(a.Location()).Date()
	return int(time.Date(by, bm, bd, 0, 0, 0, 0, time.UTC).Sub(time.Date(ay, am, ad, 0, 0, 0, 0, time.UTC)) / (24 * time.Hour))
}

// tomorrow is the midnight after t.
func tomorrow(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
}

// daysIn counts the days of t's month.
func daysIn(t time.Time) int { return monthOf(t).AddDate(0, 1, -1).Day() }

// numbers writes from through to, counting either way.
func numbers(from, to int) []string {
	step := 1
	if to < from {
		step = -1
	}
	var out []string
	for n := from; n != to+step; n += step {
		out = append(out, strconv.Itoa(n))
	}
	return out
}

// twelve reports whether times here use AM and PM.
func twelve() bool {
	c := ui.Current()
	// Region 是 Reader：装配期 Peek 一次就够，时钟制不会中途换。
	if hc := c.Region().Peek().HourCycle; hc != 0 {
		return hc == 12
	}
	return i18n.HourCycle(locale()) == 12
}

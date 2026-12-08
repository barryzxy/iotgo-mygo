package project

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SprintHeaderOptions word the header; Goal is optional.
type SprintHeaderOptions struct{ Left, One, Today, Ended, Day, DateFormat, Goal string }

// SprintHeader shows sprint name, dates, and days left.
func SprintHeader(name string, start, end time.Time, o SprintHeaderOptions) ui.Element {
	c := ui.Current()
	if name == "" || !end.After(start) {
		panic(fmt.Sprintf("project: SprintHeader %q has invalid dates", name))
	}
	def(&o.Left, "%d days left")
	def(&o.One, "1 day left")
	def(&o.Today, "Ends today")
	def(&o.Ended, "Ended")
	def(&o.Day, "Day %d of %d")
	def(&o.DateFormat, "Jan 02")
	t := c.Theme()
	loc := end.Location()
	now := c.Now().In(loc)
	// Calendar days in the deadline's zone, counted without Sub.
	left := max(0, dayNumber(end)-dayNumber(now))
	days := max(1, dayNumber(end)-dayNumber(start.In(loc)))
	secs := end.Unix() - now.Unix()
	if secs > 0 {
		midnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, loc)
		next := midnight
		if end.Before(midnight) {
			next = end
		}
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(next.Sub(now) + time.Millisecond)
	}
	day := min(days, max(1, days-left+1))
	text, ink := fmt.Sprintf(o.Left, left), s.Palette.Accent
	switch {
	case secs <= 0:
		text, ink = o.Ended, s.Palette.TextMuted
	case left == 0:
		text, ink = o.Today, s.Palette.Danger
	case left == 1:
		text, ink = o.One, s.Palette.Warning
	case left <= 2:
		ink = s.Palette.Warning
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(3)))
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile("zap", s.Palette.Accent)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("calendar-range", 12)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(start.Format(o.DateFormat)+" – "+end.Format(o.DateFormat)).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				})
			})
			kit.Chip(text, ink)
		})
		if o.Goal != "" {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Start)).Children(func() {
				glyph("target", 14).Style(s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Goal).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
			})
		}
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
			progress(float64(day)/float64(days), ink)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(fmt.Sprintf(o.Day, day, days)).Style(s.FontSize(t.Rem(0.7)))
		})
	})
	return root
}

// dayNumber numbers v's calendar date in its own zone.
func dayNumber(v time.Time) int64 {
	return time.Date(v.Year(), v.Month(), v.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400
}

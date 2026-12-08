package schedule

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DayViewOptions word the day; Now overrides the clock.
type DayViewOptions struct {
	Now                time.Time
	Format, Count, One string
}

// DayView shows hours with events and a moving now line.
func DayView(day time.Time, events []Event, o DayViewOptions) ui.Element {
	c := ui.Current()
	validEvents("DayView", events)
	def(&o.Format, "Monday, January 2")
	def(&o.Count, "%d events")
	def(&o.One, "1 event")
	t := c.Theme()
	now := o.Now
	// The day reads its clock through a signal: given an instant the caller wants
	// frozen, the view says so back; otherwise a minute clock walks on its own and
	// re-arms from within each tick, which is what the old per-frame c.After did.
	clock := func() time.Time { return now }
	if now.IsZero() {
		now = c.Now()
		clock = ticking(now, time.Minute).Get
	}
	now = now.In(day.Location())
	hourH := t.Space(10)
	count := len(lanesOf(events, day))
	root := card()
	// The grid opens on the first event, or an hour before now while the day
	// is
	// today. A scroll state is asked for its offset when it gets bound, so the
	// starting position is set before the view tracks it.
	open := firstHour([]time.Time{day}, events)
	if sameDate(now, day) {
		open = max(0, float32(now.Hour()-1))
	}
	scroll := ui.NewScrollState()
	scroll.ScrollTo(0, open*hourH)
	root.Children(func() {
		kit.CardHead("calendar-days", day.Format(o.Format), func() {
			text := fmt.Sprintf(o.Count, count)
			if count == 1 {
				text = o.One
			}
			kit.Chip(text, s.Palette.Accent)
		})
		// TODO(mygo 1.0): .Height(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.ScrollView().TrackScroll(scroll).Style(s.Width(s.Fill), s.Height(t.Space(80))).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(2), t.Space(1), 0)).Children(func() {
				gutter(hourH)
				dayColumn(day, events, clock, hourH, func(e Event, top, height float32) {
					// TODO(mygo 1.0): .Left(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Right(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := ui.Column().Style(s.Position(s.Absolute), s.Left(t.Space(1)), s.Right(t.Space(1)), s.Top(top), s.Height(height))
					kit.Arrive(eventBox(e, day.Location(), b, never), s.Transform{X: t.Space(2)}, 0)
				})
			})
		})
	})
	return root
}

// lanesOf lists the events that touch day.
func lanesOf(events []Event, day time.Time) []Event {
	var out []Event
	for _, lane := range lanes(events, day, 0) {
		out = append(out, lane...)
	}
	return out
}

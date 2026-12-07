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
	if now.IsZero() {
		now = c.Now()
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
		// TODO(mygo 1.0): .Add is not in 1.0: see docs/ui/migration.md
		c.After(now.Truncate(time.Minute).Add(time.Minute).Sub(now))
	}
	now = now.In(day.Location())
	hourH := t.Space(10)
	count := len(lanesOf(events, day))
	root := card()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
	scroll := ui.Local(root, "scroll", func() *ui.ScrollState {
		open := firstHour([]time.Time{day}, events)
		if sameDate(now, day) {
			open = max(0, float32(now.Hour()-1))
		}
		return &ui.ScrollState{Y: open * hourH}
	})
	root.Children(func() {
		kit.CardHead("calendar-days", day.Format(o.Format), func() {
			text := fmt.Sprintf(o.Count, count)
			if count == 1 {
				text = o.One
			}
			kit.Chip(text, s.Palette.Accent)
		})
		// TODO(mygo 1.0): .Height(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.ScrollView().TrackScroll(*scroll).Style(s.Width(s.Fill), s.Height(t.Space(80))).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(2), t.Space(1), 0)).Children(func() {
				gutter(hourH)
				dayColumn(day, events, now, hourH, func(e Event, top, height float32) {
					// TODO(mygo 1.0): .Left(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Right(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := ui.Column().Style(s.Position(s.Absolute), s.Left(t.Space(1)), s.Right(t.Space(1)), s.Top(top), s.Height(height))
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(eventBox(e, day.Location(), b, false), s.Transform{X: t.Space(2)}, 0)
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

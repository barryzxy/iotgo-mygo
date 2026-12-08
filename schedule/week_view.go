package schedule

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WeekViewOptions are the week labels; Now overrides the clock.
type WeekViewOptions struct {
	DayFormat string
	Now       time.Time
}

// WeekView shows days with hours and event blocks; cue Select.
func WeekView(days []time.Time, events []Event, selected *string, o WeekViewOptions) ui.Element {
	c := ui.Current()
	if len(days) != 7 || selected == nil {
		panic("schedule: WeekView needs seven days and selection")
	}
	def(&o.DayFormat, "Mon 02")
	validEvents("WeekView", events)
	now := o.Now
	if now.IsZero() {
		now = c.Now()
	}
	t := c.Theme()
	hourH := t.Space(10)
	root := card()
	// The grid opens at the earliest event of the week. The state is told where
	// to
	// start before the scroll view binds it, which is when it gets read.
	scroll := ui.NewScrollState()
	scroll.ScrollTo(0, firstHour(days, events)*hourH)
	// One mirror for the whole week: the seven columns write the caller's pointer
	// through the same signal, so choosing a block restyles every column at once
	// rather than only the one whose rebuild ran the click.
	sel := ptrString(selected)
	clock := ticking(now, time.Minute).Get
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(2), 0), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			// TODO(mygo 1.0): .Width(t.Space(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(t.Space(11)), s.NoShrink(true))
			for _, day := range days {
				today := sameDate(now, day)
				label := day.Format(o.DayFormat)
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(0, t.Space(0.5))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.TextMuted.Mix(t.Accent, unit(today))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(label).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0), s.TextColor(t.TextMuted.Mix(t.Accent, unit(today))))
				})
			}
		})
		// TODO(mygo 1.0): .Height(t.Space(90)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.ScrollView().TrackScroll(scroll).Style(s.Width(s.Fill), s.Height(t.Space(90))).Children(func() {
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				gutter(hourH)
				for _, day := range days {
					// The column carries no state of its own, so it needs no key the
					// old rebuild pass used to tell one column's children from the
					// next; the day it shows is fixed for the life of the view.
					dayColumn(day, events, clock, hourH, func(e Event, top, height float32) {
						on := func() bool { return sel.Get() == e.ID }
						// TODO(mygo 1.0): .Left(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Right(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						b := ui.ButtonBase().Label(e.Title).Style(s.Position(s.Absolute), s.Left(t.Space(0.5)), s.Right(t.Space(0.5)), s.Top(top), s.Height(height)).Checked(on)
						kit.Press(eventBox(e, day.Location(), b, on))
						b.OnClick(func() {
							if sel.Get() != e.ID {
								sel.Set(e.ID)
								sound.Play(sound.Select)
								kit.Log("WeekView", "selected", "event", e.ID)
							}
						})
					})
				}
			})
		})
	})
	return root
}

// gutter is the hour label column.
func gutter(hourH float32) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(t.Space(11)), s.NoShrink(true)).Children(func() {
		for h := range 24 {
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Height(hourH), s.Padding(0, t.Space(1.5), 0, 0)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(time.Date(2000, 1, 1, h, 0, 0, 0, time.UTC).Format("15:04")).Style(s.FontSize(t.Rem(0.65)), s.AlignSelf(s.End))
			})
		}
	})
}

// firstHour opens the grid at the earliest event, else 8.
func firstHour(days []time.Time, events []Event) float32 {
	first, found := float32(24), false
	for _, day := range days {
		for _, e := range events {
			if from, _, ok := span(e, day); ok {
				first, found = min(first, max(0, float32(int(hours(from, day)))-1)), true
			}
		}
	}
	if !found {
		return 8
	}
	return first
}

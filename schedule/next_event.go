package schedule

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NextEventOptions word the card; In takes the countdown.
type NextEventOptions struct{ Label, In, Started, DateFormat string }

// NextEvent shows the next event with countdown.
func NextEvent(event Event, o NextEventOptions) ui.Element {
	c := ui.Current()
	validEvent("NextEvent", event)
	def(&o.Label, "Next event")
	def(&o.In, "in %s")
	def(&o.Started, "Happening now")
	def(&o.DateFormat, "Mon, Jan 2")
	t := c.Theme()
	ink := inks(t)[event.Tint]
	// The card keeps a second clock of its own until the event starts, then stops
	// re-arming: a countdown that has run out has nothing left to count, and waking
	// the app every second to redraw the same "Happening now" chip wastes the frame.
	clock := tickingTo(c.Now(), time.Second, func(at time.Time) bool { return !at.Before(event.Start) })
	left := func() int64 { return secsTo(clock.Get(), event.Start) }
	root := kit.Card().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Stretch), s.Overflow(s.Clip)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Width(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(t.Space(1.5)), s.NoShrink(true), s.Background(ink))
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(ink)).Children(func() {
				glyph("calendar-clock", 14)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Label).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
			// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(event.Title).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
			meta("clock", event.Start.Format(o.DateFormat)+" · "+eventText(event, event.Start.Location()))
			if event.Place != "" {
				meta("map-pin", event.Place)
			}
			// The countdown and the "happening now" chip are two faces of one card,
			// so the branch is a binding: crossing the event's start swaps the number
			// for the chip when the clock gets there, not when the view was made.
			ui.Show(func() bool { return left() > 0 },
				func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(1.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(func() string { return fmt.Sprintf(o.In, countdown(left())) }).Style(s.FontSize(t.Rem(1.4)), s.FontWeight(s.Bold), s.TextColor(ink))
				},
				func() {
					kit.Arrive(kit.Chip(o.Started, s.Palette.Success), s.Transform{Scale: 0.8}, 0)
				})
		})
	})
	return root
}

// secsTo is whole seconds from now to then, counted from Unix times because Sub
// saturates past 292 years. It rounds the same way the old build-time arithmetic
// did, so a countdown holds at 1 until the instant it counts to has arrived.
func secsTo(now, then time.Time) int64 {
	secs := then.Unix() - now.Unix()
	if then.Nanosecond() > now.Nanosecond() {
		secs++
	}
	return secs
}

// countdown is d hh:mm:ss, the days only when present.
func countdown(secs int64) string {
	clock := fmt.Sprintf("%02d:%02d:%02d", secs/3600%24, secs/60%60, secs%60)
	if days := secs / 86400; days > 0 {
		return fmt.Sprintf("%dd %s", days, clock)
	}
	return clock
}

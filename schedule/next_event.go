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
	now := c.Now()
	// Whole seconds from Unix times: Sub saturates past 292 years.
	secs := event.Start.Unix() - now.Unix()
	if event.Start.Nanosecond() > now.Nanosecond() {
		secs++
	}
	if secs > 0 {
		frac := time.Duration((event.Start.Nanosecond() - now.Nanosecond() + 1e9) % 1e9)
		if frac == 0 {
			frac = time.Second
		}
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(frac + time.Millisecond)
	}
	root := kit.Card().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Stretch), s.Overflow(s.Clip)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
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
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(secs > 0)
			if secs > 0 {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.In, countdown(secs))).Style(s.FontSize(t.Rem(1.4)), s.FontWeight(s.Bold), s.TextColor(ink))
			} else {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(o.Started, s.Palette.Success), s.Transform{Scale: 0.8}, 0)
			}
		})
	})
	return root
}

// countdown is d hh:mm:ss, the days only when present.
func countdown(secs int64) string {
	clock := fmt.Sprintf("%02d:%02d:%02d", secs/3600%24, secs/60%60, secs%60)
	if days := secs / 86400; days > 0 {
		return fmt.Sprintf("%dd %s", days, clock)
	}
	return clock
}

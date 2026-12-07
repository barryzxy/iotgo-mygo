package shop

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DayHours is one weekday, Sunday first; empty Open means shut.
type DayHours struct {
	Day, Open, Close string
}

// StoreHoursOptions word the card; Opens takes day and time.
type StoreHoursOptions struct{ Title, Open, Closed, Shut, Closes, Opens string }

// StoreHours shows open now, the next change and the week.
func StoreHours(now time.Time, hours []DayHours, o StoreHoursOptions) ui.Element {
	c := ui.Current()
	if len(hours) != 7 || now.IsZero() {
		panic(fmt.Sprintf("shop: StoreHours needs seven days and the time, got %d days", len(hours)))
	}
	for _, day := range hours {
		if day.Day == "" || (day.Open == "") != (day.Close == "") {
			panic(fmt.Sprintf("shop: StoreHours day %q needs a name and both times or neither", day.Day))
		}
		if day.Open != "" {
			clockMinutes(day.Open)
			clockMinutes(day.Close)
		}
	}
	for i, day := range hours {
		next := hours[(i+1)%7]
		if day.Open != "" && next.Open != "" && clockMinutes(day.Open) > clockMinutes(day.Close) &&
			clockMinutes(next.Open) <= clockMinutes(day.Close) {
			panic(fmt.Sprintf("shop: StoreHours %q runs past %q opening", day.Day, next.Day))
		}
	}
	def(&o.Title, "Store hours")
	def(&o.Open, "Open now")
	def(&o.Closed, "Closed now")
	def(&o.Shut, "Closed")
	def(&o.Closes, "Closes at %s")
	def(&o.Opens, "Opens %s at %s")
	t := c.Theme()
	open, next := openAt(hours, now)
	today := int(now.Weekday())
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		status, ink := o.Closed, s.Palette.Danger
		if open {
			status, ink = o.Open, s.Palette.Success
		}
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.TextColor(s.Palette.TextMuted)).
				Children(func() { ui.Icon(icon.Must("store")).Style(s.Width(18), s.Height(18)) })
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(o.Title).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
				if next != "" {
					line := fmt.Sprintf(o.Closes, next)
					if !open {
						line = fmt.Sprintf(o.Opens, hours[nextDay(hours, now)].Day, next)
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(line).Style(s.FontSize(t.Rem(0.75)))
				}
			})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			pill := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			pill.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.12) }, ui.Snappy).Get)).Style(s.TextColor(ink))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(pill, s.Transform{Scale: 0.8}, 150*time.Millisecond).Children(func() {
				ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999), s.Background(ink))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(status).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)))
		list.Children(func() {
			for i, day := range hours {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				on := i == today
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Radius(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.08 * unit(on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Space(1.5)), s.Background(s.Palette.
					Accent.Alpha(0.08*unit(on))))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					name := ui.Text(day.Day).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
					text := day.Open + "–" + day.Close
					if day.Open == "" {
						text = o.Shut
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					value := kit.Numeric(text).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
					switch {
					case on:
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
						name.Style(s.FontWeight(s.Bold)).Style(s.TextColor(s.Palette.Accent))
						// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
						value.Style(s.FontWeight(s.Bold))
					case day.Open == "":
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						name.Style(s.TextColor(s.Palette.TextMuted))
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						value.Style(s.TextColor(s.Palette.TextMuted))
					}
				})
			}
		})
	})
	return root
}

func clockMinutes(value string) int {
	parsed, err := time.Parse("15:04", value)
	if err != nil {
		panic(fmt.Sprintf("shop: StoreHours needs HH:MM times, got %q", value))
	}
	return parsed.Hour()*60 + parsed.Minute()
}

// openAt reports whether it is open and the next change.
func openAt(hours []DayHours, now time.Time) (bool, string) {
	minute := now.Hour()*60 + now.Minute()
	wd := int(now.Weekday())
	today, previous := hours[wd], hours[(wd+6)%7]
	if previous.Open != "" {
		if start, end := clockMinutes(previous.Open), clockMinutes(previous.Close); start > end && minute < end {
			return true, previous.Close
		}
	}
	if today.Open != "" {
		start, end := clockMinutes(today.Open), clockMinutes(today.Close)
		if minute >= start && (start > end || minute < end) {
			return true, today.Close
		}
	}
	if d := nextDay(hours, now); d >= 0 {
		return false, hours[d].Open
	}
	return false, ""
}

// nextDay is the next opening weekday, -1 if never open.
func nextDay(hours []DayHours, now time.Time) int {
	wd := int(now.Weekday())
	if today := hours[wd]; today.Open != "" && now.Hour()*60+now.Minute() < clockMinutes(today.Open) {
		return wd
	}
	for d := 1; d <= 7; d++ {
		if hours[(wd+d)%7].Open != "" {
			return (wd + d) % 7
		}
	}
	return -1
}

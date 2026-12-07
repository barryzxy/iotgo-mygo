package schedule

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BookingOptions are the booking labels; Done takes day and slot.
type BookingOptions struct{ Title, Confirm, DayFormat, Done string }

// Booking chooses day and slot then confirms; cue Success.
func Booking(days []time.Time, slots []string, day *int, slot *string, confirmed *bool, o BookingOptions) (root, confirm ui.Element) {
	c := ui.Current()
	if len(days) == 0 || len(slots) == 0 || day == nil || slot == nil || *day < -1 || *day >= len(days) || confirmed == nil {
		panic("schedule: Booking has invalid data")
	}
	for i, value := range slots {
		if value == "" || slices.Contains(slots[:i], value) {
			panic(fmt.Sprintf("schedule: Booking slot %q is empty or repeated", value))
		}
	}
	for i, date := range days {
		for _, prior := range days[:i] {
			if prior.Equal(date) {
				panic(fmt.Sprintf("schedule: Booking day %v repeats", date))
			}
		}
	}
	def(&o.Title, "Book a time")
	def(&o.Confirm, "Book")
	def(&o.DayFormat, "Mon 02")
	def(&o.Done, "Booked for %s at %s")
	t := c.Theme()
	ready := *day >= 0 && slices.Contains(slots, *slot)
	root = card()
	root.Children(func() {
		kit.CardHead("calendar-check", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3)))
		list.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Children(func() {
				for i, date := range days {
					text := date.Format(o.DayFormat)
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(instant(date))
					b := pill(text, *day == i, s.Palette.Accent, func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(text).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if b.Clicked() && *day != i {
						*day, *confirmed = i, false
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Booking", "day", "index", i)
					}
				}
			})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			grid := ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(1.5)))
			grid.Children(func() {
				for i, value := range slots {
					c.Key(value)
					b := pill(value, *slot == value, s.Palette.Accent, func() {
						glyph("clock", 12)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(value).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					})
					kit.Stagger(grid, b, i)
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if b.Clicked() && *slot != value {
						*slot, *confirmed = value, false
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Booking", "slot", "index", i)
					}
				}
			})
			c.Key("confirm")
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			confirm = kit.Press(ui.ButtonBase().Label(o.Confirm).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.TextColor(s.Palette.
				AccentText)).Disabled(!ready || *confirmed))
			confirm.Background(confirm.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(confirm.Hovered())), ui.Snappy))
			confirm.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph("calendar-check", 16)
					ui.Text(o.Confirm).Style(s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if *confirmed && ready {
				c.Key("done")
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(s.Palette.Success.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				banner := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
					Success.Alpha(0.12)), s.TextColor(s.Palette.
					Success))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(banner, s.Transform{Y: t.Space(1), Scale: 0.97}, 0).Children(func() {
					glyph("circle-check", 16)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf(o.Done, days[*day].Format(o.DayFormat), *slot).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
				})
			}
		})
	})
	if confirm.Clicked() && ready && !*confirmed {
		*confirmed = true
		root.SetChanged()
		sound.Play(sound.Success)
		kit.Log("Booking", "confirmed")
	}
	return root, confirm
}

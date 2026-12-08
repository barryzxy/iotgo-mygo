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
	// The three pieces of the caller's state are mirrored, so a pill can report
	// being the chosen day or slot on every frame and the banner can appear when
	// the booking lands, with no pass asked to rebuild the card.
	dayBy, slotBy, booked := ptrInt(day), ptrString(slot), ptrBool(confirmed)
	ready := func() bool { return dayBy.Get() >= 0 && slices.Contains(slots, slotBy.Get()) }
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
					// The day a pill names never changes, so it needs no key the old
					// rebuild pass used to tell one day's chips from the next.
					b := pill(text, func() bool { return dayBy.Get() == i }, s.Palette.Accent, func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(text).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
					b.OnClick(func() {
						if dayBy.Get() != i {
							dayBy.Set(i)
							booked.Set(false)
							sound.Play(sound.Select)
							kit.Log("Booking", "day", "index", i)
						}
					})
				}
			})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			grid := ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(1.5)))
			grid.Children(func() {
				for i, value := range slots {
					b := pill(value, func() bool { return slotBy.Get() == value }, s.Palette.Accent, func() {
						glyph("clock", 12)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(value).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					})
					kit.Stagger(grid, b, i)
					b.OnClick(func() {
						if slotBy.Get() != value {
							slotBy.Set(value)
							booked.Set(false)
							sound.Play(sound.Select)
							kit.Log("Booking", "slot", "index", i)
						}
					})
				}
			})
			// The button's ink and its shut state are both readings: a booked card
			// goes quiet, and picking another day or slot wakes it again, with no
			// pass asked to rebuild the card.
			confirm = kit.Press(ui.ButtonBase().Label(o.Confirm).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.TextColor(s.Palette.
				AccentText)).Disabled(func() bool { return !ready() || booked.Get() })).Key("confirm")
			confirmHovered := hover(confirm)
			confirm.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(confirmHovered())) }, ui.Snappy).Get))
			confirm.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph("calendar-check", 16)
					ui.Text(o.Confirm).Style(s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			// ui.Show keeps the banner in step with the two signals it depends on:
			// the day and slot read inside it are taken when the branch is made,
			// which is the moment the booking landed on whatever is chosen.
			ui.Show(func() bool { return booked.Get() && ready() }, func() {
				banner := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
					Success.Alpha(0.12)), s.TextColor(s.Palette.
					Success)).Key("done")
				kit.Arrive(banner, s.Transform{Y: t.Space(1), Scale: 0.97}, 0).Children(func() {
					glyph("circle-check", 16)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf(o.Done, days[dayBy.Get()].Format(o.DayFormat), slotBy.Get()).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
				})
			})
		})
	})
	confirm.OnClick(func() {
		if ready() && !booked.Get() {
			booked.Set(true)
			sound.Play(sound.Success)
			kit.Log("Booking", "confirmed")
		}
	})
	return root, confirm
}

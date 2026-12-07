package schedule

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EventCardOptions format the event's date.
type EventCardOptions struct{ DateFormat string }

// EventCard shows title, time, place, and a color bar.
func EventCard(event Event, o EventCardOptions) ui.Element {
	c := ui.Current()
	validEvent("EventCard", event)
	def(&o.DateFormat, "Mon, Jan 2")
	t := c.Theme()
	ink := inks(t)[event.Tint]
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Stretch), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{X: -t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Width(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(t.Space(1)), s.NoShrink(true), s.Radius(999), s.Background(ink))
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
			ui.Text(event.Title).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
			meta("clock", event.Start.Format(o.DateFormat)+" · "+eventText(event, event.Start.Location()))
			if event.Place != "" {
				meta("map-pin", event.Place)
			}
		})
	})
	return root
}

// meta is a muted icon and text line.
func meta(name, text string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.MinWidth(0), s.TextColor(s.Palette.TextMuted)).Children(func() {
		glyph(name, 12)
		// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(t.Rem(0.75)), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
	})
}

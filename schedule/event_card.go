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
	t := ui.Untrack(c.Theme)
	ink := inks(t)[event.Tint]
	root := kit.Card().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Stretch), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{X: -t.Space(2)}, 0)
	root.Children(func() {
		ui.Box().Style(s.Width(t.Space(1)), s.NoShrink(true), s.Radius(999), s.Background(ink))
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
	t := ui.Untrack(c.Theme)
	ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.MinWidth(0), s.TextColor(s.Palette.TextMuted)).Children(func() {
		glyph(name, 12)
		ui.Text(text).Style(s.FontSize(t.Rem(0.75)), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
	})
}

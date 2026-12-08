package schedule

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stop is one itinerary stop; Icon names a Lucide glyph.
type Stop struct {
	Time, Title, Place, Icon string
}

// TripDay is one itinerary day and stops.
type TripDay struct {
	Label, Date string
	Stops       []Stop
}

// Itinerary shows trip days with stops on a rail.
func Itinerary(days []TripDay) ui.Element {
	c := ui.Current()
	if len(days) == 0 {
		panic("schedule: Itinerary needs days")
	}
	for _, day := range days {
		if day.Label == "" || len(day.Stops) == 0 {
			panic(fmt.Sprintf("schedule: Itinerary day %q needs stops", day.Label))
		}
		for _, stop := range day.Stops {
			if stop.Title == "" || stop.Icon == "" {
				panic(fmt.Sprintf("schedule: Itinerary day %q has a stop without title or icon", day.Label))
			}
			icon.Must(stop.Icon)
		}
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleGroup)
	root.Children(func() {
		n := 0
		for i, day := range days {
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					kit.Chip(day.Label, s.Palette.Accent)
					if day.Date != "" {
						kit.Muted(day.Date).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					}
				})
				for k, stop := range day.Stops {
					last := k == len(day.Stops)-1
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch)).Key(k)
					kit.Stagger(root, row, n).Children(func() {
						kit.Numeric(stop.Time).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.Width(t.Space(11)), s.NoShrink(true), s.Padding(t.Space(2), 0, 0, 0))
						rail := ui.Column().Style(s.Width(t.Space(8)), s.NoShrink(true), s.Align(s.Center))
						rail.Draw(func(p *ui.Painter, r ui.Rect) {
							if !last {
								x := r.X + r.W/2
								p.Line(x, r.Y+t.Space(8), x, r.Y+r.H, 1, s.Palette.Border)
							}
						})
						rail.Children(func() { tile(stop.Icon, s.Palette.Accent) })
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5)), s.Padding(t.Space(1), 0, t.Space(3), 0)).Children(func() {
							ui.Text(stop.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
							if stop.Place != "" {
								meta("map-pin", stop.Place)
							}
						})
					})
					n++
				}
			}).Key(i)
		}
	})
	return root
}

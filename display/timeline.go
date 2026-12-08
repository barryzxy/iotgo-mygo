package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Timeline staggers vertical events with dots and a line.
func Timeline(events []string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
		for i, event := range events {
			row := ui.Row().Key(i).Style(s.Gap(t.Space(2)), s.Align(s.Start))
			kit.Arrive(row, s.Transform{Y: 4}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Column().Style(s.Width(t.Space(2)), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999), s.Background(s.Palette.Accent))
					if i < len(events)-1 {
						ui.Box().Style(s.Width(1), s.Height(t.Space(6)), s.Background(s.Palette.Border))
					}
				})
				ui.Text(event).Style(s.Grow(1))
			})
		}
	})
}

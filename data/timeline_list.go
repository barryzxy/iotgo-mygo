package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Moment is a dated title and text.
type Moment struct{ Date, Title, Text string }

// TimelineList lays dated rows on a line; they stagger in.
func TimelineList(label string, moments []Moment) ui.Element {
	c := ui.Current()
	if label == "" || len(moments) == 0 {
		panic(fmt.Sprintf("data: TimelineList %q needs moments", label))
	}
	for _, m := range moments {
		if m.Date == "" || m.Title == "" {
			panic(fmt.Sprintf("data: TimelineList %q moments need a date and title", label))
		}
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		for i, m := range moments {
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch)).Key(i)
			kit.Arrive(row, s.Transform{X: t.Space(-3)}, time.Duration(i)*60*time.Millisecond).Children(func() {
				kit.Muted(m.Date).Style(s.Width(t.Space(24)), s.NoShrink(true), s.TextAlign(s.End), s.Padding(t.Space(0.5), 0, 0, 0))
				ui.Column().Style(s.Width(t.Space(3)), s.NoShrink(true), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(t.Space(3)), s.Height(t.Space(3))).Style(s.NoShrink(true), s.Radius(999), s.Background(s.Palette.Accent), s.Margin(t.Space(1), 0, 0, 0))
					if i < len(moments)-1 {
						ui.Box().Style(s.Width(1), s.Grow(1), s.Background(s.Palette.Border))
					}
				})
				ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5)), s.Padding(0, 0, t.Space(4), 0)).Children(func() {
					ui.Text(m.Title).Style(s.FontWeight(s.Bold))
					if m.Text != "" {
						kit.Muted(m.Text)
					}
				})
			})
		}
	})
}

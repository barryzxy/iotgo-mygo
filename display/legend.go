package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LegendItem pairs a swatch color with a label.
type LegendItem struct {
	Label string
	Color s.Color
}

// Legend fades in swatches with labels.
func Legend(items []LegendItem) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3))).Children(func() {
		for i, item := range items {
			if item.Label == "" || item.Color.A == 0 {
				panic("display: Legend items need a label and color")
			}
			row := ui.Row().Key(i).Style(s.Gap(t.Space(1)), s.Align(s.Center))
			kit.Arrive(row, s.Transform{}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.Radius(t.Space(0.5)), s.Background(item.Color))
				ui.Text(item.Label).Style(s.FontSize(t.Rem(0.85)))
			})
		}
	})
}

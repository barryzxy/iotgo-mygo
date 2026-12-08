package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MetricTileOptions word the tile; Note sits under the value.
type MetricTileOptions struct{ Icon, Note string }

// MetricTile shows a value, its delta and a sparkline.
func MetricTile(label, value, delta string, points []float64, o MetricTileOptions) ui.Element {
	c := ui.Current()
	if label == "" || value == "" || len(points) < 2 {
		panic(fmt.Sprintf("dashboard: MetricTile %q needs a label, a value and two points", label))
	}
	def(&o.Icon, "activity")
	t := ui.Untrack(c.Theme)
	ink := s.Palette.Accent
	if falling(delta) {
		ink = s.Palette.Danger
	}
	root := card().Style(s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile(o.Icon, ink)
			kit.Muted(label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			if delta != "" {
				deltaChip(delta)
			}
		})
		ui.Column().Style(s.Gap(t.Space(0.5))).Children(func() {
			kit.Numeric(value).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.8)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			if o.Note != "" {
				kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
			}
		})
		values := make([]Point, len(points))
		for i, point := range points {
			values[i] = Point{Value: point}
		}
		series(fmt.Sprintf("MetricTile %q", label), values, ink).Style(s.Height(t.Space(14)))
	})
	return root
}

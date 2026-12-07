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
	t := c.Theme()
	ink := s.Palette.Accent
	if falling(delta) {
		ink = s.Palette.Danger
	}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()))
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile(o.Icon, ink)
			kit.Muted(label).FontSize(t.Rem(0.85)).Grow(1).MinWidth(0).SingleLine()
			if delta != "" {
				deltaChip(delta)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Gap(t.Space(0.5))).Children(func() {
			kit.Numeric(value).Bold().FontSize(t.Rem(1.8)).Shrink(0).ContentTransition(ui.ContentTransition{Numeric: true})
			if o.Note != "" {
				kit.Muted(o.Note).FontSize(t.Rem(0.75)).Shrink(0)
			}
		})
		values := make([]Point, len(points))
		for i, point := range points {
			values[i] = Point{Value: point}
		}
		// TODO(mygo 1.0): .Height(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		series(fmt.Sprintf("MetricTile %q", label), values, ink).Style(s.Height(t.Space(14)))
	})
	return root
}

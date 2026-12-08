package chart

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// Note labels point At of series Series.
type Note struct {
	At, Series int
	Text       string
}

// AnnotatedOptions tune an Annotated.
type AnnotatedOptions = LineOptions

// Annotated draws lines with labeled notes on points.
func Annotated(label string, labels []string, series []Series, notes []Note, at *int, o AnnotatedOptions) ui.Element {
	c := ui.Current()
	for _, n := range notes {
		if n.Text == "" || n.At < 0 || n.At >= len(labels) || n.Series < 0 || n.Series >= len(series) {
			panic(fmt.Sprintf("chart: Annotated %q notes need text on a known point", label))
		}
	}
	t := ui.Untrack(c.Theme)
	return lines(label, labels, series, at, look{curve: mc.CurveMonotone, h: o.Height, format: o.Format, comp: "Annotated",
		over: func(_ ui.Element, _ mc.Linear, xs []float32, aims [][]float32, _ *ui.Signal[int]) {
			for k, n := range notes {
				x, y := xs[n.At], aims[n.Series][n.At]
				mc.Point(x, y, t.Space(2.5), t.Space(2.5)).Style(s.Radius(999), s.Background(s.Palette.Warning), spring)
				mc.Anchor(x, y, s.Center, s.End, func() {
					note := ui.Text(n.Text).Style(s.NoWrap(true), s.FontSize(t.Rem(0.7)), s.Padding(t.Space(0.5), t.Space(1.5)), s.Radius(t.Radius), s.Background(t.Warning.Mix(t.Background, 0.8)), s.BorderWidth(1), s.BorderColor(s.Palette.
						Warning), s.Margin(0, 0, t.Space(2.5), 0))
					kit.Arrive(note, s.Transform{Y: t.Space(2)}, 300*time.Millisecond+time.Duration(k)*80*time.Millisecond)
				})
			}
		}})
}

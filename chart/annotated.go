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
	t := c.Theme()
	return lines(label, labels, series, at, look{curve: mc.CurveMonotone, h: o.Height, format: o.Format, comp: "Annotated",
		over: func(_ ui.Element, _ mc.Linear, xs []float32, aims [][]float32, _ int) {
			for k, n := range notes {
				x, y := xs[n.At], aims[n.Series][n.At]
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(fmt.Sprintf("dot.%d", k))
				mc.Point(x, y, t.Space(2.5), t.Space(2.5)).Radius(999).Background(s.Palette.Warning).Transition(spring)
				c.Key(fmt.Sprintf("note.%d", k))
				mc.Anchor(x, y, s.Center, s.End, func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(t.Warning.Mix(t.Background, 0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Margin(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					note := ui.Text(n.Text).Style(s.NoWrap(true), s.FontSize(t.Rem(0.7)), s.Padding(t.Space(0.5), t.Space(1.5)), s.Radius(t.Radius), s.Background(t.Warning.Mix(t.Background, 0.8)), s.BorderWidth(1), s.BorderColor(s.Palette.
						Warning), s.Margin(0, 0, t.Space(2.5), 0))
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(note, s.Transform{Y: t.Space(2)}, 300*time.Millisecond+time.Duration(k)*80*time.Millisecond)
				}).Transition(spring)
			}
		}})
}

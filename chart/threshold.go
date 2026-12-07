package chart

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// ThresholdOptions tune a Threshold.
type ThresholdOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
	// Format prints a value; "%g" when empty.
	Format string
	// Limit words the limit line; it takes the value.
	Limit string
}

// Threshold draws a line; points past limit turn danger.
func Threshold(label string, labels []string, vs []float64, limit float64, at *int, o ThresholdOptions) ui.Element {
	c := ui.Current()
	finite("Threshold", label, limit)
	def(&o.Format, "%g")
	def(&o.Limit, "Limit %s")
	t := c.Theme()
	return lines(label, labels, []Series{{Name: label, Values: vs}}, at, look{curve: mc.CurveMonotone, h: o.Height,
		format: o.Format, comp: "Threshold", also: []float64{limit},
		over: func(_ ui.Element, y mc.Linear, xs []float32, aims [][]float32, _ int) {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("limit")
			mc.RuleY(y.At(limit), 1).Background(s.Palette.Danger.Alpha(0.6)).Transition(spring)
			c.Key("limit.label")
			mc.Anchor(1, y.At(limit), s.End, s.End, func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Margin(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(o.Limit, fmt.Sprintf(o.Format, limit))).Style(s.NoWrap(true), s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.Danger), s.Margin(0, 0, t.Space(0.5), 0))
			}).Transition(spring)
			for i, v := range vs {
				c.Key(fmt.Sprintf("pt.%d", i))
				ink := tone(t, 0)
				if v > limit {
					ink = s.Palette.Danger
				}
				d := mc.Point(xs[i], aims[0][i], t.Space(2.5), t.Space(2.5)).Radius(999).Transition(spring)
				d.Background(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get)
			}
		}})
}

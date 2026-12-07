package chart

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// CrosshairOptions tune a Crosshair.
type CrosshairOptions = LineOptions

// Crosshair crosses the hovered point, reading values.
func Crosshair(label string, labels []string, series []Series, at *int, o CrosshairOptions) ui.Element {
	c := ui.Current()
	def(&o.Format, "%g")
	t := c.Theme()
	return lines(label, labels, series, at, look{curve: mc.CurveMonotone, h: o.Height, format: o.Format, comp: "Crosshair",
		// The cross follows the hover: the view runs once, so the marks live
		// in a dynamic that reads the signal mc.Select moves.
		over: func(_ ui.Element, _ mc.Linear, _ []float32, aims [][]float32, hover *ui.Signal[int]) {
			ui.Dynamic(func() {
				i := hover.Get()
				if i < 0 {
					return
				}
				for s := range series {
					mc.RuleY(aims[s][i], 1).Style(style.Background(tone(t, s).Alpha(0.5)), spring).Key(fmt.Sprint("rule", s))
					mc.Anchor(0, aims[s][i], style.Start, style.Center, func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Textf(o.Format, series[s].Values[i]).Style(style.NoWrap(true), style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.Padding(t.Space(0.25), t.Space(1)), style.Radius(t.Radius/2), style.Background(tone(t, s)), style.TextColor(style.Palette.
							AccentText))
					})
				}
			})
		}})
}

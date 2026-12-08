package chart

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// OHLCOptions tune an OHLC.
type OHLCOptions = CandlesOptions

// OHLC ticks open and close on range lines.
func OHLC(label string, candles []Candle, at *int, o OHLCOptions) ui.Element {
	c := ui.Current()
	labels, lo, hi := ohlc("OHLC", label, candles)
	chosen("OHLC", label, at, len(candles))
	picked := sel(at)
	def(&o.Format, "%g")
	def(&o.Tip, "%s: open %s, high %s, low %s, close %s")
	t := ui.Untrack(c.Theme)
	x := mc.NewBand(labels...).Padding(0.35, 0.15)
	y := mc.NewLinear(lo, hi).Nice(4)
	ticks := y.Ticks(4)
	xs := make([]float32, len(candles))
	for i := range candles {
		xs[i] = x.At(i)
	}
	describe := func(i int) string { return worded(o, candles[i]) }
	root := ui.Column().Style(s.Width(s.Fill))
	// The hover is the component's own signal, which mc.Select moves.
	hover := ui.NewSignal(-1)
	return root.Children(func() {
		plot(label, mc.Axes{Left: ticks, Bottom: x.Ticks()}, o.Height, func(area ui.Element) {
			// Candles are painted, so the grow-in rides the painter's clock.
			ramp := rampOf()
			shown := sprung(area, y, candles)
			area.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				grid(t, ticks)(p, r)
				for i, k := range shown {
					ink := s.Palette.Success
					if candles[i].Close < candles[i].Open {
						ink = s.Palette.Danger
					}
					if at := picked.Get(); at >= 0 && at != i {
						ink = ink.Alpha(0.4)
					}
					mid, m := mc.X(r, x.At(i)), (k[0]+k[3])/2
					w := (mc.X(r, x.Band(i).Hi) - mc.X(r, x.Band(i).Lo)) / 2
					g := ramp(p)
					open, shut := mc.Y(r, m+(k[0]-m)*g), mc.Y(r, m+(k[3]-m)*g)
					p.Line(mid, mc.Y(r, m+(k[1]-m)*g), mid, mc.Y(r, m+(k[2]-m)*g), 2, ink)
					p.Line(mid-w, open, mid, open, 2, ink)
					p.Line(mid, shut, mid+w, shut, 2, ink)
				}
			}))
			// The candles dim by the choice, which lands in the self-drawing:
			// an effect turns a picked change into a repaint.
			ui.Effect(func() {
				picked.Get()
				area.Repaint()
			})
			follow(root, area, picked, hover, xs, 1, describe, "OHLC")
		})
	})
}

package chart

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// Candle is a period's open, high, low and close.
type Candle struct {
	Label                  string
	Open, High, Low, Close float64
}

// CandlesOptions tune a Candles or an OHLC.
type CandlesOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
	// Format prints a value; "%g" when empty.
	Format string
	// Tip words a candle: label, open, high, low, close.
	Tip string
}

// Candles draws bodies from open to close on wicks.
func Candles(label string, candles []Candle, at *int, o CandlesOptions) ui.Element {
	c := ui.Current()
	labels, lo, hi := ohlc("Candles", label, candles)
	chosen("Candles", label, at, len(candles))
	picked := sel(at)
	def(&o.Format, "%g")
	def(&o.Tip, "%s: open %s, high %s, low %s, close %s")
	t := c.Theme()
	x := mc.NewBand(labels...).Padding(0.35, 0.15)
	y := mc.NewLinear(lo, hi).Nice(4)
	ticks := y.Ticks(4)
	root := ui.Column().Style(s.Width(s.Fill))
	return root.Children(func() {
		plot(label, mc.Axes{Left: ticks, Bottom: x.Ticks()}, o.Height, func(area ui.Element) {
			g := float64(grow())
			shown := sprung(area, y, candles)
			area.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				grid(t, ticks)(p, r)
				for i, k := range shown {
					mid, m, gg := mc.X(r, x.At(i)), (k[0]+k[3])/2, float32(g)
					p.Line(mid, mc.Y(r, m+(k[1]-m)*gg), mid, mc.Y(r, m+(k[2]-m)*gg), 1, s.Palette.TextMuted)
				}
			}))
			for i, k := range candles {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				ink := s.Palette.Success
				if k.Close < k.Open {
					ink = s.Palette.Danger
				}
				m := (k.Open + k.Close) / 2
				span := y.Span(m+(min(k.Open, k.Close)-m)*g, m+(max(k.Open, k.Close)-m)*g)
				span.Hi = max(span.Hi, span.Lo+0.004)
				mark(root, picked, i, x.Band(i), span, ink, worded(o, k), "Candles")
			}
		})
	})
}

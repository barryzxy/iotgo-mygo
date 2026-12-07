package chart

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// GaugeChartOptions tune a GaugeChart.
type GaugeChartOptions struct {
	// Bands are rising band tops: green, amber, red.
	Bands []float64
	Size  float32
	// Format prints the value; "%g" when empty.
	Format string
}

// GaugeChart is a half arc with bands and a needle.
func GaugeChart(label string, value, lo, hi float64, o GaugeChartOptions) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("chart: GaugeChart needs a label")
	}
	finite("GaugeChart", label, append([]float64{value, lo, hi}, o.Bands...)...)
	if hi <= lo || value < lo || value > hi {
		panic(fmt.Sprintf("chart: GaugeChart %q needs lo < hi holding the value", label))
	}
	for i, b := range o.Bands {
		if b <= lo || b > hi || (i > 0 && b <= o.Bands[i-1]) {
			panic(fmt.Sprintf("chart: GaugeChart %q bands must rise within lo to hi", label))
		}
	}
	def(&o.Format, "%g")
	t := c.Theme()
	size := side("GaugeChart", label, o.Size, t.Space(56))
	inks := []style.Color{style.Palette.Success, style.Palette.Warning, style.Palette.Danger}
	tip := fmt.Sprintf("%s: "+o.Format, label, value)
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Align(style.Center), style.Gap(t.Space(1)))
	return root.Children(func() {
		box := ui.Box().Style(style.Width(size), style.Height(size/2+t.Space(2))).Role(ui.RoleMeter).Label(label).Range(lo, hi, value).Tooltip(tip)
		// The needle and the grow both move at paint: handles read per frame,
		// not values snapshotted once, as the view runs once.
		swing := ui.AnimateTo(func() float32 { return float32((value - lo) / (hi - lo)) }, ui.Bouncy)
		g := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+size/2
			outer := size/2 - t.Space(1)
			arc := func(a, b float64, ink style.Color) {
				s := mc.Slice{Start: -math.Pi/2 + math.Pi*(a-lo)/(hi-lo), End: -math.Pi/2 + math.Pi*(b-lo)/(hi-lo)}
				p.FillPath(mc.Sector(cx, cy, outer*0.78, outer, s), ink)
			}
			from := lo
			for i, b := range o.Bands {
				arc(from, b, inks[min(i, 2)].Alpha(0.75))
				from = b
			}
			rest := style.Palette.Border
			if len(o.Bands) > 0 {
				rest = inks[min(len(o.Bands), 2)].Alpha(0.75)
			}
			arc(from, hi, rest)
			a := -math.Pi/2 + math.Pi*float64(swing.Get()*g.Get())
			tx, ty := mc.Polar(cx, cy, outer*0.9, a)
			var needle ui.Path
			needle.MoveTo(cx, cy).LineTo(tx, ty)
			p.StrokePath(&needle, 3, style.Palette.Text)
			p.FillPath(new(ui.Path).Circle(cx, cy, t.Space(1.5)), style.Palette.Text)
		}))
		// TODO(mygo 1.0): .FontSize(t.Rem(1.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(fmt.Sprintf(o.Format, value)).Style(style.FontSize(t.Rem(1.3)), style.FontWeight(style.Bold)).ContentTransition(ui.ContentTransition{Numeric: true})
	})
}

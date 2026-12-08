package chart

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// mark is a focusable bar that tips, springs and picks. Its box arrives as a
// function, because the view runs once: the element is styled from it each frame
// the grow-in moves, so a bar rises without being made again. The choice rides a
// sel signal, so a pick re-evaluates every mark's ink instead of rebuilding
// the plot; the hover is a local signal for the same reason. root is the
// element the component hands back, so a pick can tell its OnChange.
func mark(root ui.Element, picked *ui.Signal[int], i int, x, y func() mc.Span, ink style.Color, tip, comp string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := ui.Box().Style(style.Dynamic(func() style.Attr {
		return mc.RectStyle(x(), y())
	})).Focusable().Label(tip).Tooltip(tip).Style(style.Radius(t.Radius / 2))
	hover := ui.NewSignal(false)
	b.OnHover(hover.Set)
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		out := ink
		if at := picked.Get(); at >= 0 && at != i {
			out = out.Alpha(0.4)
		}
		if hover.Get() {
			out = out.Mix(t.Text, 0.15)
		}
		return out
	}, ui.Snappy).Get))
	b.OnClick(func() {
		choose(root, picked, i, comp)
	})
	return b
}

// spot is chart.Point for a mark that moves: the place and the size are read
// as
// the element is styled, so a growing dot stays centered as it swells. The size
// rides Style and not BaseStyle, which decodes its attributes as constants and
// so refuses a function.
func spot(x, y, d func() float32) ui.Element {
	var mark ui.Element
	ui.Row().Style(
		style.Position(style.Absolute),
		style.Left(func() style.Length { return style.Percent(100 * x()) }),
		style.Top(func() style.Length { return style.Percent(100 * (1 - y())) }),
		style.Width(0), style.Height(0), style.Align(style.Center),
	).Children(func() {
		ui.Column().Style(style.Width(0), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			mark = ui.Box().Style(style.Width(d), style.Height(d), style.NoShrink(true))
		})
	})
	return mark
}

// dot is a focusable point that tips, springs and picks. The ring lights on
// hover or selection through an animated width rather than a restyled element.
func dot(root ui.Element, picked *ui.Signal[int], i int, x, y, d func() float32, ink style.Color, tip, comp string) ui.Element {
	b := spot(x, y, d).Focusable().Label(tip).Tooltip(tip).Style(style.Radius(999))
	hover := ui.NewSignal(false)
	b.OnHover(hover.Set)
	lit := ui.AnimateTo(func() float32 {
		if hover.Get() || picked.Get() == i {
			return 2
		}
		return 0
	}, ui.Snappy)
	b.Style(style.BorderWidth(lit.Get), style.BorderColor(style.Palette.Text.Alpha(0.6)))
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		if at := picked.Get(); at >= 0 && at != i {
			return ink.Alpha(0.35)
		}
		return ink
	}, ui.Snappy).Get))
	b.OnClick(func() {
		choose(root, picked, i, comp)
	})
	return b
}

// grouped sets each series' bars side by side per label.
func grouped(comp, label string, labels []string, series []Series, at *int, o LineOptions) ui.Element {
	c := ui.Current()
	vals, names := table(comp, label, labels, series)
	chosen(comp, label, at, len(labels))
	def(&o.Format, "%g")
	t := ui.Untrack(c.Theme)
	var all []float64
	for _, vs := range vals {
		all = append(all, vs...)
	}
	x := mc.NewBand(labels...).Padding(0.25, 0.1)
	y := mc.NewLinear(extent(all...)).Nice(4)
	ticks := y.Ticks(4)
	picked := sel(at)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
	return root.Children(func() {
		plot(label, mc.Axes{Left: ticks, Bottom: x.Ticks()}, o.Height, func(area ui.Element) {
			g := growth()
			area.Draw(grid(t, ticks))
			for i := range labels {
				band := x.Band(i)
				w := (band.Hi - band.Lo) / float32(len(vals))
				for s, vs := range vals {
					span := mc.Span{Lo: band.Lo + w*float32(s), Hi: band.Lo + w*float32(s+1)}
					tip := fmt.Sprintf("%s, %s: "+o.Format, labels[i], names[s], vs[i])
					mark(root, picked, i, static(span), risen(g, y, vs[i]), tone(t, s), tip, comp).Key(fmt.Sprint(i, s))
				}
			}
		})
		legend(names)
	})
}

// dots places points, sized by Size when sized.
func dots(label string, points []Point, at *int, o LineOptions, sized bool, comp string) ui.Element {
	c := ui.Current()
	var names []string
	var xs, ys []float64
	top := 0.0
	for _, pt := range points {
		finite(comp, label, pt.X, pt.Y, pt.Size)
		if pt.Size < 0 {
			panic(fmt.Sprintf("chart: %s %q sizes must not be negative", comp, label))
		}
		names, xs, ys = append(names, pt.Name), append(xs, pt.X), append(ys, pt.Y)
		top = max(top, pt.Size)
	}
	named(comp, label, names)
	chosen(comp, label, at, len(points))
	def(&o.Format, "%g")
	t := ui.Untrack(c.Theme)
	x := mc.NewLinear(extent(xs...)).Nice(5)
	y := mc.NewLinear(extent(ys...)).Nice(4)
	ticks := y.Ticks(4)
	picked := sel(at)
	root := ui.Column().Style(style.Width(style.Fill))
	return root.Children(func() {
		plot(label, mc.Axes{Left: ticks, Bottom: x.Ticks(5)}, o.Height, func(area ui.Element) {
			g := growth()
			area.Draw(grid(t, ticks))
			for i, pt := range points {
				d := t.Space(3)
				if sized && top > 0 {
					d = t.Space(3) + t.Space(9)*float32(math.Sqrt(pt.Size/top))
				}
				tip := fmt.Sprintf("%s: "+o.Format+", "+o.Format, pt.Name, pt.X, pt.Y)
				b := dot(root, picked, i, num(x.At(pt.X)), num(y.At(pt.Y)), growBy(g, d), tone(t, i%4).Alpha(0.75), tip, comp)
				b.Key(i)
			}
		})
	})
}

// sample checks groups and returns names and every value.
func sample(comp, label string, groups []Group) (names []string, all []float64) {
	for _, g := range groups {
		if len(g.Values) == 0 {
			panic(fmt.Sprintf("chart: %s %q groups need values", comp, label))
		}
		finite(comp, label, g.Values...)
		names, all = append(names, g.Name), append(all, g.Values...)
	}
	named(comp, label, names)
	return names, all
}

// ohlc checks candles and returns labels and the range.
func ohlc(comp, label string, candles []Candle) (labels []string, lo, hi float64) {
	if len(candles) == 0 {
		panic(fmt.Sprintf("chart: %s %q needs candles", comp, label))
	}
	lo, hi = candles[0].Low, candles[0].High
	for _, k := range candles {
		finite(comp, label, k.Open, k.High, k.Low, k.Close)
		if k.Low > min(k.Open, k.Close) || k.High < max(k.Open, k.Close) {
			panic(fmt.Sprintf("chart: %s %q candles need low and high around open and close", comp, label))
		}
		labels = append(labels, k.Label)
		lo, hi = min(lo, k.Low), max(hi, k.High)
	}
	named(comp, label, labels)
	if hi == lo {
		hi = lo + 1
	}
	return labels, lo, hi
}

// worded is a candle's tip in the caller's words.
func worded(o CandlesOptions, k Candle) string {
	f := func(v float64) string { return fmt.Sprintf(o.Format, v) }
	return fmt.Sprintf(o.Tip, k.Label, f(k.Open), f(k.High), f(k.Low), f(k.Close))
}

// sprung eases each candle's open, high, low, close fractions.
func sprung(e ui.Element, y mc.Linear, candles []Candle) [][]float32 {
	out := make([][]float32, len(candles))
	for i, k := range candles {
		out[i] = eased(fmt.Sprint("k", i), []float32{y.At(k.Open), y.At(k.High), y.At(k.Low), y.At(k.Close)})
	}
	return out
}

// spark is a tiny drawing whose hovered value tips. The pointer lands through
// OnPointerMove, and an Effect repaints the drawing when the hot index moves;
// the tooltip is a binding, so it follows the same signal without a rebuild.
func spark(label string, vs []float64, o SparklineOptions, comp string, draw func(p *ui.Painter, r ui.Rect, ys []float32, g float32, hot int, ink style.Color)) ui.Element {
	c := ui.Current()
	if label == "" || len(vs) == 0 {
		panic(fmt.Sprintf("chart: %s %q needs values", comp, label))
	}
	finite(comp, label, vs...)
	def(&o.Format, "%g")
	t := ui.Untrack(c.Theme)
	for _, v := range []float32{o.Width, o.Height} {
		if v < 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			panic(fmt.Sprintf("chart: %s %q sizes must be finite and not negative", comp, label))
		}
	}
	if o.Width == 0 {
		o.Width = t.Space(30)
	}
	if o.Height == 0 {
		o.Height = t.Space(8)
	}
	lo, hi := mc.Extent(vs...)
	if hi == lo {
		hi = lo + 1
	}
	box := ui.Box().Style(style.Width(o.Width), style.Height(o.Height)).Role(ui.RoleImage).Label(label)
	hot := ui.NewSignal(-1)
	box.OnPointerMove(func(x, _ float32) {
		hot.Set(min(int(x/o.Width*float32(len(vs))), len(vs)-1))
	})
	box.OnHover(func(in bool) {
		if !in {
			hot.Set(-1)
		}
	})
	shown := springs("v", vs)
	box.Tooltip(func() string {
		if i := hot.Get(); i >= 0 {
			return fmt.Sprintf(o.Format, shown[i])
		}
		return label
	})
	ys := make([]float32, len(vs))
	for i, v := range shown {
		ys[i] = float32((v - lo) / (hi - lo))
	}
	// The path is painted, not styled, so no binding follows the growth for it:
	// the painter's own clock carries the phase and asks for the next frame.
	ramp := rampOf()
	ui.Effect(func() {
		hot.Get()
		box.Repaint()
	})
	return box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) { draw(p, r, ys, ramp(p), hot.Peek(), style.Palette.Accent) }))
}

// values checks a value per label.
func values(comp, label string, labels []string, vs []float64) {
	named(comp, label, labels)
	if len(vs) != len(labels) {
		panic(fmt.Sprintf("chart: %s %q needs a value per label", comp, label))
	}
	finite(comp, label, vs...)
}

// table checks series of a value per label.
func table(comp, label string, labels []string, series []Series) (vals [][]float64, names []string) {
	named(comp, label, labels)
	if len(series) == 0 {
		panic(fmt.Sprintf("chart: %s %q needs series", comp, label))
	}
	for _, s := range series {
		if len(s.Values) != len(labels) {
			panic(fmt.Sprintf("chart: %s %q series need a value per label", comp, label))
		}
		finite(comp, label, s.Values...)
		vals, names = append(vals, s.Values), append(names, s.Name)
	}
	named(comp, label, names)
	return vals, names
}

// extent is lo to hi with zero, never empty.
func extent(vs ...float64) (float64, float64) {
	lo, hi := mc.Extent(vs...)
	lo, hi = min(lo, 0), max(hi, 0)
	if lo == hi {
		hi = lo + 1
	}
	return lo, hi
}

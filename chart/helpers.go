// Package chart draws data with MyGo's ui/chart.
package chart

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// tone is series i's color: theme hues, lighter each lap.
func tone(t *ui.Theme, i int) s.Color {
	base := []s.Color{t.Accent, t.Success, t.Warning, t.Danger}
	return base[i%len(base)].Mix(t.Background, 0.35*float32(i/len(base)%3))
}

// growth is the grow-in animation, read where a mark is styled. It is a value
// to follow, not a number to take: the view runs once, so a mark that
// wants to
// rise asks for its span from a function reading this.
func growth() *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
}

// rampOf is the same rise for a Draw function: a path is painted, not styled,
// so
// nothing subscribes for it and the painter's clock drives the phase instead.
// Both run 0 to 1 over 700 ms with the same easing, so marks and
// paths rise
// together.
func rampOf() func(p *ui.Painter) float32 {
	return kit.Ramp(700*time.Millisecond, ui.EaseOut)
}

// static is a span that holds its place while the chart grows: the band a
// bar
// stands in, or the row of a heat map.
func static(s mc.Span) func() mc.Span { return func() mc.Span { return s } }

// risen is a bar's span from the scale's zero up to value, stretched by the
// growth. The value is scaled and not the fraction, so the bar lifts off the
// scale's own zero line even when the domain dips below it, which is what
// y.Span(0, v*g) did while the view still ran every frame.
func risen(g *ui.Animated, y mc.Linear, value float64) func() mc.Span {
	return grown(g, y, 0, value)
}

// grown is a span from lo to hi measured out from the scale's zero as
// g rises:
// a bar lifts off the zero line, and the segment of a stack lifts together
// with
// the segments under it.
func grown(g *ui.Animated, y mc.Linear, lo, hi float64) func() mc.Span {
	return func() mc.Span {
		k := float64(g.Get())
		return y.Span(lo*k, hi*k)
	}
}

// reaching is a span from a fixed base toward a value, as far along as
// the
// growth has got: a waterfall step still falling to where it lands.
func reaching(g *ui.Animated, y mc.Linear, base, value float64) func() mc.Span {
	return func() mc.Span { return y.Span(base, base+(value-base)*float64(g.Get())) }
}

// num is a fraction that holds its place, for a mark that only fades.
func num(v float32) func() float32 { return func() float32 { return v } }

// stretching is a span whose far end runs out from its near one as g
// rises, for
// a mark that is not drawn from the scale's zero: a gantt task starting where
// it
// starts and reaching toward its end.
func stretching(g *ui.Animated, s mc.Span) func() mc.Span {
	return func() mc.Span { return mc.Span{Lo: s.Lo, Hi: s.Lo + (s.Hi-s.Lo)*g.Get()} }
}

// growBy is a size rising with g, for a dot's diameter.
func growBy(g *ui.Animated, v float32) func() float32 {
	return func() float32 { return v * g.Get() }
}

// spring moves marks to new values.
var spring = ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Size: true, Colors: true, Shadow: true})

// springs eases each value to its target.
//
// 起手值取 Peek：这是造补间时抄下的当前值，不是订阅——装配体里 Get 会被 1.0 记成
// 「读一次就再也不跟」，而跟着目标走的是 AnimateTo 自己挂的那条 Watch。
func springs(_ string, vs []float64) []float64 {
	out := make([]float64, len(vs))
	for i := range vs {
		idx := i
		out[i] = float64(ui.AnimateTo(func() float32 { return float32(vs[idx]) }, ui.Snappy).Peek())
	}
	return out
}

// eased springs plotted fractions as marks' layout springs.
func eased(_ string, fs []float32) []float32 {
	out := make([]float32, len(fs))
	for i := range fs {
		idx := i
		out[i] = ui.AnimateTo(func() float32 { return fs[idx] }, ui.Snappy).Peek()
	}
	return out
}

// finite panics on NaN or infinite values.
func finite(component, label string, vs ...float64) {
	for _, v := range vs {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			panic(fmt.Sprintf("chart: %s %q values must be finite", component, label))
		}
	}
}

// chosen checks a selection is -1 or below n.
func chosen(component, label string, at *int, n int) {
	if at == nil || *at < -1 || *at >= n {
		panic(fmt.Sprintf("chart: %s %q needs a choice from -1 to %d", component, label, n-1))
	}
}

// sel bridges the host's *int choice into a signal: the view runs once, so a
// pick must move a signal for every mark's ink binding to re-evaluate, and the
// Watch mirrors writes back onto the pointer the host reads. The poll lets the
// host change the choice from outside without a remount.
func sel(at *int) *ui.Signal[int] {
	c := ui.Current()
	sig := ui.NewSignal(*at)
	ui.Watch(sig.Get, func(v, _ int) { *at = v })
	var poll func()
	poll = func() {
		if v := *at; v != sig.Peek() {
			sig.Set(v)
		}
		c.After(16*time.Millisecond, poll)
	}
	c.After(16*time.Millisecond, poll)
	return sig
}

// choose picks i on a click; sel carries it to every mark's bindings, and the
// root's SetChanged tells the host that it was the user who moved the choice,
// which is what its OnChange waits for (the app writing its pointer is not).
func choose(root ui.Element, picked *ui.Signal[int], i int, component string) {
	picked.Set(i)
	root.SetChanged()
	sound.Play(sound.Select)
	kit.Log(component, "chose", "index", i)
}

// bools bridges the host's *[]bool toggles into a signal, the way sel does an
// *int: the view runs once, so hiding a series must wake the bindings that
// read it. The equal func lets a signal hold a slice; the poll catches flags
// the host flips without telling the component. Writes from the component land
// on the host at the same step, so no Watch mirrors back.
func bools(p *[]bool) *ui.Signal[[]bool] {
	c := ui.Current()
	// The signal holds a copy: the host's flags live in the array it handed
	// over, so without a copy an in-place flip would compare equal to the
	// value the signal already carries and wake nothing.
	sig := ui.NewSignalFunc(append([]bool(nil), *p...), func(a, b []bool) bool { return slices.Equal(a, b) })
	var poll func()
	poll = func() {
		if !slices.Equal(*p, sig.Peek()) {
			sig.Set(append([]bool(nil), *p...))
		}
		c.After(16*time.Millisecond, poll)
	}
	c.After(16*time.Millisecond, poll)
	return sig
}

// def fills an empty copy field.
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// height is h, or the default for zero.
func height(h float32) float32 {
	c := ui.Current()
	if h < 0 || math.IsNaN(float64(h)) || math.IsInf(float64(h), 0) {
		panic("chart: Height must be finite and not negative")
	}
	if h == 0 {
		return ui.Untrack(c.Theme).Space(56)
	}
	return h
}

// side is a size v, or fallback for zero.
func side(comp, label string, v, fallback float32) float32 {
	if v < 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		panic(fmt.Sprintf("chart: %s %q sizes must be finite and not negative", comp, label))
	}
	if v == 0 {
		return fallback
	}
	return v
}

// plot is a labeled plot with muted axis labels.
func plot(label string, axes mc.Axes, h float32, build func(area ui.Element)) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	axes.Label = func(_ mc.Side, tick mc.Tick) {
		ui.Text(tick.Label).Style(s.NoWrap(true), s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted))
	}
	return mc.Plot(axes, build).Label(label).Style(s.Width(s.Fill)).Style(s.Height(height(h))).Style(s.Gap(t.Space(1.5)))
}

// grid draws a hairline at each tick.
func grid(t *ui.Theme, ticks []mc.Tick) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) {
		for _, tick := range ticks {
			y := mc.Y(r, tick.At)
			p.Line(r.X, y, r.X+r.W, y, 1, t.Border)
		}
	}
}

// follow tips the hovered point; a click picks it. picked is the component's
// sel bridge, so a choose lands on the host pointer through its Watch; hover
// is the component's own signal, which mc.Select moves as the pointer runs.
// root is the element the component returns, so the choose reports itself to
// the host's OnChange.
func follow(root ui.Element, area ui.Element, picked *ui.Signal[int], hover *ui.Signal[int], xs []float32, top float32, describe func(i int) string, component string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	mc.Select(area, mc.Selection{
		Index:    hover,
		Xs:       func() []float32 { return xs },
		Describe: describe,
	})
	area.OnClick(func() {
		if i := hover.Peek(); i >= 0 {
			choose(root, picked, i, component)
		}
	})
	ui.Dynamic(func() {
		if i := hover.Get(); i >= 0 {
			mc.RuleX(xs[i], 1).Style(s.Background(s.Palette.TextMuted.Alpha(0.5)))
			mc.Anchor(xs[i], top, s.Center, s.End, func() {
				tip := ui.Text(describe(i)).Style(s.NoWrap(true), s.FontSize(t.Rem(0.75)), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
					Background), s.BorderWidth(1), s.BorderColor(s.Palette.
					Border), s.Margin(0, 0, t.Space(1), 0))
				kit.Arrive(tip, s.Transform{Y: t.Space(1)}, 0)
			})
		}
	})
}

// legend lists series names by their colors.
func legend(names []string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(s.Wrap(true), s.Gap(t.Space(3))).Children(func() {
		for i, n := range names {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.Radius(999), s.Background(tone(t, i)))
				kit.Muted(n).Style(s.NoWrap(true), s.FontSize(t.Rem(0.8)))
			}).Key(i)
		}
	})
}

// named checks names are non-empty and distinct.
func named(component, label string, names []string) {
	if label == "" || len(names) == 0 {
		panic(fmt.Sprintf("chart: %s needs a label and names", component))
	}
	seen := map[string]bool{}
	for _, n := range names {
		if n == "" || seen[n] {
			panic(fmt.Sprintf("chart: %s %q names need text and no twins", component, label))
		}
		seen[n] = true
	}
}

// minTime is the earlier of a and b.
func minTime(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

// maxTime is the later of a and b.
func maxTime(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// Package chart draws data with MyGo's ui/chart.
package chart

import (
	"fmt"
	"math"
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

// grow rises 0 to 1 once, as marks first show.
func grow(e ui.Element) float32 {
	return e.Keyframes("crychic.grow", []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
}

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// spring moves marks to new values.
var spring = ui.ElementTransition{Animation: &ui.Snappy}

// springs eases each value to its target on e.
func springs(e ui.Element, key string, vs []float64) []float64 {
	out := make([]float64, len(vs))
	for i, v := range vs {
		out[i] = float64(e.AnimateTo(fmt.Sprintf("%s.%d", key, i), float32(v), ui.Snappy))
	}
	return out
}

// eased springs plotted fractions as marks' layout springs.
func eased(e ui.Element, key string, fs []float32) []float32 {
	out := make([]float32, len(fs))
	for i, f := range fs {
		out[i] = e.AnimateTo(fmt.Sprintf("%s.%d", key, i), f, ui.Snappy)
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

// pick selects i on a click.
func pick(root ui.Element, at *int, i int, component string) {
	*at = i
	root.SetChanged()
	sound.Play(sound.Select)
	kit.Log(component, "chose", "index", i)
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
		return c.Theme().Space(56)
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
	t := c.Theme()
	axes.Label = func(_ mc.Side, tick mc.Tick) {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(tick.Label).Style(s.NoWrap(true), s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted))
	}
	return mc.Plot(axes, build).Label(label).FillWidth().Height(height(h)).Gap(t.Space(1.5))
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

// follow tips the hovered point; a click picks it.
func follow(root, area ui.Element, at, hover *int, xs []float32, top float32, describe func(i int) string, component string) {
	c := ui.Current()
	t := c.Theme()
	mc.Select(area, hover, xs, describe)
	if area.Clicked() && *hover >= 0 {
		pick(root, at, *hover, component)
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if i := *hover; i >= 0 {
		mc.RuleX(xs[i], 1).Background(s.Palette.TextMuted.Alpha(0.5))
		mc.Anchor(xs[i], top, s.Center, s.End, func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			tip := ui.Text(describe(i)).Style(s.NoWrap(true), s.FontSize(t.Rem(0.75)), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
				Background), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Margin(0, 0, t.Space(1), 0))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(tip, s.Transform{Y: t.Space(1)}, 0)
		})
	}
}

// legend lists series names by their colors.
func legend(names []string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Wrap(true), s.Gap(t.Space(3))).Children(func() {
		for i, n := range names {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .Background(tone(t, i)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Size(t.Space(2.5), t.Space(2.5)).Style(s.Radius(999), s.Background(tone(t, i)))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(n).Style(s.NoWrap(true), s.FontSize(t.Rem(0.8)))
			})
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

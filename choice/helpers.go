package choice

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var drawIn = ui.Animation{Duration: 160 * time.Millisecond}

// unit converts on to an animation target.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// box is a check box whose mark strokes in.
func box(row ui.Element, on, mixed bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.Box().Style(style.Width(t.Space(4)), style.Height(t.Space(4))).Style(style.Radius(t.Space(1)), style.NoShrink(true))
	fill, edge := style.Palette.Background, t.Border.Mix(t.Text, 0.25)
	if on || mixed {
		fill, edge = style.Palette.Accent, style.Palette.Accent
	} else if row.Hovered() {
		edge = style.Palette.Accent
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return fill }, ui.Snappy).Get)).Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return edge }, ui.Snappy).Get))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	drawn := b.AnimateTo("mark", unit(on || mixed), drawIn)
	dash := b.AnimateTo("dash", unit(mixed), ui.Snappy)
	return b.DrawOver(func(p *ui.Painter, r ui.Rect) { mark(p, r, drawn, dash, t.Space(0.5), style.Palette.AccentText) })
}

// mark strokes a check, part drawn, morphed toward a dash.
func mark(p *ui.Painter, r ui.Rect, drawn, dash, width float32, col style.Color) {
	if drawn <= 0 {
		return
	}
	check := [3][2]float32{{0.22, 0.52}, {0.42, 0.71}, {0.78, 0.31}}
	flat := [3][2]float32{{0.25, 0.5}, {0.5, 0.5}, {0.75, 0.5}}
	var pts [3][2]float32
	for i := range pts {
		pts[i] = [2]float32{
			r.X + r.W*(check[i][0]+(flat[i][0]-check[i][0])*dash),
			r.Y + r.H*(check[i][1]+(flat[i][1]-check[i][1])*dash),
		}
	}
	a, b := span(pts[0], pts[1]), span(pts[1], pts[2])
	left := (a + b) * min(drawn, 1)
	line := [][2]float32{pts[0]}
	if left <= a {
		line = append(line, along(pts[0], pts[1], left/a))
	} else {
		line = append(line, pts[1], along(pts[1], pts[2], (left-a)/b))
	}
	p.StrokePolyline(line, width, col)
}

func span(a, b [2]float32) float32 {
	return float32(math.Hypot(float64(b[0]-a[0]), float64(b[1]-a[1])))
}

func along(a, b [2]float32, f float32) [2]float32 {
	return [2]float32{a[0] + (b[0]-a[0])*f, a[1] + (b[1]-a[1])*f}
}

// dot is a radio circle whose center springs in.
func dot(row ui.Element, on bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Radius(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	d := ui.Box().Style(style.Width(t.Space(4)), style.Height(t.Space(4))).Style(style.Radius(t.Space(2)), style.NoShrink(true))
	fill, edge := style.Palette.Background, t.Border.Mix(t.Text, 0.25)
	if on {
		fill, edge = style.Palette.Accent, style.Palette.Accent
	} else if row.Hovered() {
		edge = style.Palette.Accent
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	d.Style(style.Background(ui.AnimateColorTo(func() style.Color { return fill }, ui.Snappy).Get)).Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return edge }, ui.Snappy).Get))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	k := d.AnimateTo("dot", unit(on), ui.Bouncy)
	return d.DrawOver(func(p *ui.Painter, r ui.Rect) {
		s := t.Space(1.5) * max(k, 0)
		p.Fill(ui.Rect{X: r.X + (r.W-s)/2, Y: r.Y + (r.H-s)/2, W: s, H: s}, style.Palette.AccentText, s/2)
	})
}

// track is a switch track whose knob springs across.
func track(on bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	w, h, in := t.Space(9), t.Space(5), t.Space(0.5)
	// TODO(mygo 1.0): .Radius(h / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	tr := ui.Box().Style(style.Width(w), style.Height(h)).Style(style.Radius(h/2), style.NoShrink(true))
	off := t.Border.Mix(t.Text, 0.15)
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	tr.Style(style.Background(ui.AnimateColorTo(func() style.Color { return off.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
	return tr.Children(func() {
		// TODO(mygo 1.0): .Top(in) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Left(in) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Radius(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		knob := ui.Box().Style(style.Position(style.Absolute), style.Top(in), style.Left(in), style.Radius(h), style.Background(style.Palette.AccentText), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.25)})).Style(style.Width(h-2*in), style.Height(h-2*in))

		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		knob.Style(style.Translate(knob.AnimateTo("x", (w-h)*unit(on), ui.Snappy), 0))
	})
}

// who names a component and its caller's label.
func who(component, label string) string { return fmt.Sprintf("%s %q", component, label) }

// distinct panics unless items are non-empty and unique.
func distinct(component string, items []string) {
	distinctValues(component, items, func(item string) string { return item })
}

// distinctValues panics unless text keeps them unique and non-empty.
func distinctValues[T comparable](component string, items []T, text func(T) string) {
	if len(items) == 0 {
		panic("choice: " + component + " needs items")
	}
	seen := make(map[T]bool, len(items))
	for _, item := range items {
		if text(item) == "" || seen[item] {
			panic("choice: " + component + " needs distinct, non-empty items")
		}
		seen[item] = true
	}
}

// subset panics unless selected holds distinct items.
func subset(component string, items []string, selected *[]string) {
	if selected == nil {
		panic("choice: " + component + " needs a selection")
	}
	for i, s := range *selected {
		if !slices.Contains(items, s) || slices.Contains((*selected)[:i], s) {
			panic("choice: " + component + " selection holds an unknown or repeated item")
		}
	}
}

// flip adds item when absent and removes it when present.
func flip(items []string, item string) []string {
	if i := slices.Index(items, item); i >= 0 {
		return slices.Delete(slices.Clone(items), i, i+1)
	}
	return append(slices.Clone(items), item)
}

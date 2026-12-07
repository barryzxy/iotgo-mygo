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

// wheel is a drawing whose parts hover and pick.
type wheel struct {
	label, comp string
	n           int
	// size is the width; high the height, size when zero.
	size, high float32
	// hit finds the drawn part at x, y, or -1.
	hit      func(x, y, g float32) int
	describe func(i int) string
	draw     func(p *ui.Painter, r ui.Rect, hot int, g float32)
}

// build lays the wheel in root and returns its box. The wheel draws itself, so
// hover and choice cannot ride style bindings: they are signals an Effect
// turns into repaints, and the draw closure reads them at each paint. picked
// is the component's sel bridge, so a choose lands on the host pointer.
func (w wheel) build(root ui.Element, picked *ui.Signal[int], center func()) ui.Element {
	if w.high == 0 {
		w.high = w.size
	}
	box := ui.Box().Style(style.Width(w.size), style.Height(w.high)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Focusable().Role(ui.RoleGroup).Label(w.label)
	hot := ui.NewSignal(-1)
	under := ui.NewSignal(-1)
	// Keyframes keeps its handle on purpose: the view runs once, and the wheel
	// grows by reading the animated value while paint passes run.
	g := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	// pointed is the part under the resting pointer, kept for the click; the
	// view builds once, so handlers, not per-frame polling, move the state.
	pointed := -1
	box.OnPointerMove(func(x, y float32) {
		i := w.hit(x-w.size/2, y-w.high/2, g.Get())
		pointed = i
		// A resting pointer leaves keyboard steps alone.
		if i != under.Peek() {
			hot.Set(i)
			under.Set(i)
		}
	})
	box.OnHover(func(in bool) {
		if in {
			return
		}
		under.Set(-1)
		pointed = -1
		if !box.Focused() {
			hot.Set(-1)
		}
	})
	step := func(d int) { hot.Set((hot.Peek() + d + w.n) % w.n) }
	box.OnShortcut(0, ui.KeyRight, func() { step(1) })
	box.OnShortcut(0, ui.KeyDown, func() { step(1) })
	box.OnShortcut(0, ui.KeyLeft, func() { step(-1) })
	box.OnShortcut(0, ui.KeyUp, func() { step(-1) })
	box.OnShortcut(0, ui.KeyEscape, func() { hot.Set(-1) })
	// Keys pick the highlight; a pointer picks what it hits.
	pickHot := func() {
		if i := hot.Peek(); i >= 0 {
			choose(root, picked, i, w.comp)
		}
	}
	box.OnShortcut(0, ui.KeyEnter, pickHot)
	box.OnShortcut(0, ui.KeySpace, pickHot)
	box.OnClick(func() {
		if pointed >= 0 {
			hot.Set(pointed)
			choose(root, picked, pointed, w.comp)
		}
	})
	tip := func() string {
		if i := hot.Get(); i >= 0 {
			return w.describe(i)
		}
		return w.label
	}
	box.Tooltip(tip).Description(tip)
	// A self-drawn wheel re-renders on repaint, so every state that lands in
	// its ink goes through this effect.
	ui.Effect(func() {
		hot.Get()
		picked.Get()
		box.Repaint()
	})
	box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) { w.draw(p, r, hot.Peek(), g.Get()) }))
	if center != nil {
		box.Children(center)
	}
	return box
}

// pies draws shares as slices around a hole.
func pies(label string, names []string, vs []float64, at *int, size, hole float32, format, comp string, center func()) ui.Element {
	c := ui.Current()
	named(comp, label, names)
	if len(vs) != len(names) {
		panic(fmt.Sprintf("chart: %s %q needs a value per name", comp, label))
	}
	finite(comp, label, vs...)
	sum := 0.0
	for _, v := range vs {
		if v < 0 {
			panic(fmt.Sprintf("chart: %s %q values must not be negative", comp, label))
		}
		sum += v
	}
	if sum == 0 {
		panic(fmt.Sprintf("chart: %s %q needs a value above zero", comp, label))
	}
	chosen(comp, label, at, len(names))
	picked := sel(at)
	def(&format, "%g")
	t := c.Theme()
	size = side(comp, label, size, t.Space(56))
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Gap(t.Space(3)), style.Align(style.Center))
	root.Children(func() {
		slices := mc.Pie(springs("v", vs), 0.02)
		outer := size/2 - t.Space(2)
		inner := outer * hole
		lifts := make([]*ui.Animated, len(vs))
		for i := range vs {
			// A lifted slice springs out of the wheel while picked stays on it;
			// the animated handles are read at paint, not snapshotted.
			at := i
			lifts[at] = ui.AnimateTo(func() float32 { return unit(at == picked.Get()) }, ui.Bouncy)
		}
		wheel{label: label, comp: comp, n: len(vs), size: size,
			hit: func(x, y, g float32) int {
				// Later slices draw on top, so they hit first.
				for i := len(slices) - 1; i >= 0; i-- {
					s := slices[i]
					s.Start, s.End = s.Start*float64(g), s.End*float64(g)
					dx, dy := mc.Polar(0, 0, t.Space(1.5)*lifts[i].Get(), s.Mid())
					if _, ok := mc.SliceAt([]mc.Slice{s}, x-dx, y-dy, inner, outer); ok {
						return i
					}
				}
				return -1
			},
			describe: func(i int) string {
				return fmt.Sprintf("%s: "+format+" (%.0f%%)", names[i], vs[i], 100*vs[i]/sum)
			},
			draw: func(p *ui.Painter, r ui.Rect, hot int, g float32) {
				for i, s := range slices {
					s.Start, s.End = s.Start*float64(g), s.End*float64(g)
					cx, cy := mc.Polar(r.X+r.W/2, r.Y+r.H/2, t.Space(1.5)*lifts[i].Get(), s.Mid())
					ink := tone(t, i)
					if i == hot {
						ink = ink.Mix(t.Text, 0.15)
					}
					p.FillPath(mc.Sector(cx, cy, inner, outer, s), ink)
				}
			},
		}.build(root, picked, center)
		legend(names)
	})
	return root
}

// unit is 1 for true.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// turn is the angle of x, y clockwise from twelve.
func turn(x, y float32) float64 {
	a := math.Atan2(float64(x), float64(-y))
	if a < 0 {
		a += 2 * math.Pi
	}
	return a
}

// radius is the distance of x, y from the center.
func radius(x, y float32) float32 { return float32(math.Hypot(float64(x), float64(y))) }

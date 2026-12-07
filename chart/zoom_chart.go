package chart

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// ZoomChartOptions tune a ZoomChart.
type ZoomChartOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
	// Format prints a value; "%g" when empty.
	Format string
	// Brush names the range strip for assistive technology.
	Brush string
}

// ZoomChart shows from to to; a brush picks them.
func ZoomChart(label string, labels []string, series []Series, from, to *int, o ZoomChartOptions) ui.Element {
	c := ui.Current()
	vals, _ := table("ZoomChart", label, labels, series)
	n := len(labels)
	if n < 2 || from == nil || to == nil || *from < 0 || *from >= *to || *to >= n {
		panic(fmt.Sprintf("chart: ZoomChart %q needs from < to within %d labels", label, n))
	}
	def(&o.Brush, "Zoom range")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
	// The range rides one signal, mirrored on the host's pointers by the poll
	// below in both directions: the brush and the keys write the pointers and
	// wake the signal, and a host that edits them between mounts is picked up
	// within a tick.
	range_ := ui.NewSignal([2]int{*from, *to})
	anchor := ui.NewSignal(-1)
	seenFrom, seenTo := *from, *to
	var poll func()
	poll = func() {
		if *from != seenFrom || *to != seenTo {
			seenFrom, seenTo = *from, *to
			anchor.Set(-1)
			range_.Set([2]int{*from, *to})
		}
		c.After(16*time.Millisecond, poll)
	}
	c.After(16*time.Millisecond, poll)
	set := func(a, b int) {
		if a == *from && b == *to {
			return
		}
		*from, *to = a, b
		seenFrom, seenTo = a, b
		range_.Set([2]int{a, b})
		// The brush and the keys are the user's, so the root reports a change;
		// a host editing its pointers is not, and the poll above keeps quiet.
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("ZoomChart", "zoomed", "from", a, "to", b)
	}
	// snap widens a one-index drag into the smallest legal window.
	snap := func(lo, hi int) (int, int) {
		if lo == hi {
			hi = min(n-1, lo+1)
			lo = hi - 1
		}
		return lo, hi
	}
	at := -1 // the lines' own transient pick, as it was before
	return root.Children(func() {
		// The zoomed lines rebuild as the range moves, the way the old
		// SetChanged remount did: their scales and labels are for the window.
		ui.Dynamic(func() {
			r := range_.Get()
			sub := make([]Series, len(series))
			for s, sr := range series {
				sub[s] = Series{Name: sr.Name, Values: sr.Values[r[0] : r[1]+1]}
			}
			lines(label, labels[r[0]:r[1]+1], sub, &at, look{curve: mc.CurveMonotone, h: o.Height, format: o.Format, comp: "ZoomChart"})
		})
		// TODO(mygo 1.0): .Height(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		box := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(14)), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Focusable().
			Role(ui.RoleSlider).Label(o.Brush)
		box.Value(func() string {
			r := range_.Get()
			return labels[r[0]] + "–" + labels[r[1]]
		})
		w := box.LayoutBounds().W
		kit.Settle(box, []float32{w}, func() []float32 { return []float32{box.LayoutBounds().W} })
		// A press drops the anchor, its moves drag the window out from under
		// it, and the release lets go of both.
		box.OnPointer(func(ev ui.PointerEvent) {
			b := box.LayoutBounds()
			if b.W <= 0 {
				return
			}
			i := max(0, min(n-1, int(math.Round(float64(ev.X/b.W*float32(n-1))))))
			switch ev.Kind {
			case ui.PointerPress:
				anchor.Set(i)
			case ui.PointerMove:
				if h := anchor.Peek(); h >= 0 {
					lo, hi := snap(min(h, i), max(h, i))
					set(lo, hi)
				}
			case ui.PointerRelease:
				anchor.Set(-1)
			}
		})
		box.OnShortcut(0, ui.KeyLeft, func() {
			if r := range_.Peek(); r[0] > 0 {
				set(r[0]-1, r[1]-1)
			}
		})
		box.OnShortcut(0, ui.KeyRight, func() {
			if r := range_.Peek(); r[1] < n-1 {
				set(r[0]+1, r[1]+1)
			}
		})
		box.OnShortcut(0, ui.KeyUp, func() {
			if r := range_.Peek(); r[1]-r[0] > 1 {
				set(r[0], r[1]-1)
			}
		})
		box.OnShortcut(0, ui.KeyDown, func() {
			r := range_.Peek()
			if r[1] < n-1 {
				set(r[0], r[1]+1)
			} else if r[0] > 0 {
				set(r[0]-1, r[1])
			}
		})
		lo, hi := mc.Extent(vals[0]...)
		for _, vs := range vals[1:] {
			l, h := mc.Extent(vs...)
			lo, hi = min(lo, l), max(hi, h)
		}
		if hi == lo {
			hi = lo + 1
		}
		// The window edges glide to their new places as fractions, read at
		// paint, so a zoom walks the mask over the strip.
		x0 := ui.AnimateTo(func() float32 { return float32(range_.Get()[0]) / float32(n-1) }, ui.Snappy)
		x1 := ui.AnimateTo(func() float32 { return float32(range_.Get()[1]) / float32(n-1) }, ui.Snappy)
		box.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			xs := make([]float32, n)
			for i := range xs {
				xs[i] = float32(i) / float32(n-1)
			}
			for s, vs := range vals {
				ys := make([]float32, n)
				for i, v := range vs {
					ys[i] = 0.1 + 0.8*float32((v-lo)/(hi-lo))
				}
				p.StrokePath(mc.Line(r, xs, ys, mc.CurveMonotone), 1, tone(t, s).Alpha(0.6))
			}
			f0, f1 := x0.Get(), x1.Get()
			p.Fill(ui.Rect{X: mc.X(r, f0), Y: r.Y, W: (f1 - f0) * r.W, H: r.H}, style.Palette.Accent.Alpha(0.15), 0)
			for _, e := range []float32{f0, f1} {
				p.Line(mc.X(r, e), r.Y, mc.X(r, e), r.Y+r.H, 2, style.Palette.Accent)
			}
		}))
	})
}

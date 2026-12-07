package chart

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// StreamingOptions tune a Streaming.
type StreamingOptions struct {
	// Window is how many values show; zero gives 30.
	Window int
	// Height of the chart; zero gives the default.
	Height float32
	// Format prints a value; "%g" when empty.
	Format string
}

// Streaming scrolls its line left as values arrive. vs is taken as a
// snapshot; a host that writes new values into the same backing array (the
// way a fixed ring of samples refills itself) is followed, because the poll
// below re-reads the last value each tick.
func Streaming(label string, vs []float64, o StreamingOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(vs) == 0 {
		panic("chart: Streaming needs a label and values")
	}
	finite("Streaming", label, vs...)
	if o.Window < 0 || o.Window == 1 {
		panic(fmt.Sprintf("chart: Streaming %q window must be 2 or more", label))
	}
	if o.Window == 0 {
		o.Window = 30
	}
	def(&o.Format, "%g")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	// An arrival moves k one step left along the window and wakes the readouts;
	// shift is set to k and eases back to nought, which is what slides the
	// line in those frames. Less motion sends it to nought at once.
	k := ui.NewSignal(0)
	last := ui.NewSignal(vs[len(vs)-1])
	shift := ui.NewAnimated(0, ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.EaseOut})
	var poll func()
	poll = func() {
		if v := vs[len(vs)-1]; v != last.Peek() {
			last.Set(v)
			k.Set(min(k.Peek()+1, o.Window-1))
			shift.Set(float32(k.Peek()))
			kit.Log("Streaming", "arrived", "count", 1)
		}
		c.After(16*time.Millisecond, poll)
	}
	c.After(16*time.Millisecond, poll)
	// The window's values ride on k; the extent springs with them, and the
	// axes below re-tick as those animated bounds move.
	seen := func() []float64 {
		return vs[max(0, len(vs)-o.Window-k.Get()):]
	}
	lo := ui.AnimateTo(func() float32 {
		l, _ := mc.Extent(seen()...)
		return float32(l)
	}, ui.Snappy)
	hi := ui.AnimateTo(func() float32 {
		l, h := mc.Extent(seen()...)
		if h == l {
			h = l + 1
		}
		return float32(h)
	}, ui.Snappy)
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.End)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(label).Style(s.FontSize(t.Rem(0.8)))
			kit.Numeric(func() string { return fmt.Sprintf(o.Format, last.Get()) }).Style(s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		plot(label, mc.Axes{Ticks: func(mc.Side) []mc.Tick {
			// The axis springs between ranges: the ticks follow the animated
			// bounds, so a jump in values walks the scale over rather than
			// redrawing it in place.
			lin := mc.NewLinear(float64(lo.Get()), float64(hi.Get())).Nice(4)
			return lin.Ticks(4)
		}}, o.Height, func(area ui.Element) {
			g := grow()
			area.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				grid(t, mc.NewLinear(float64(lo.Get()), float64(hi.Get())).Nice(4).Ticks(4))(p, r)
				vals := seen()
				xs, ys := make([]float32, len(vals)), make([]float32, len(vals))
				for j, v := range vals {
					xs[j] = (float32(j-len(vals)) + float32(o.Window-1) + shift.Get()) / float32(o.Window-1)
					ys[j] = (float32(v) - lo.Get()) / max(hi.Get()-lo.Get(), 1e-6)
				}
				// TODO(mygo 1.0): .Trim is not in 1.0: see docs/ui/migration.md
				p.StrokePath(mc.Line(r, xs, ys, mc.CurveMonotone).Trim(0, g), 2, s.Palette.Accent)
				tail := len(xs) - 1
				p.FillPath(new(ui.Path).Circle(mc.X(r, xs[tail]), mc.Y(r, ys[tail]), t.Space(1.25)), s.Palette.Accent)
			}))
		})
	})
}

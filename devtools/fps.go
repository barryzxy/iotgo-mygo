package devtools

import (
	"fmt"
	"math"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FPSOptions word the meter; Target is the frame rate goal.
type FPSOptions struct {
	Unit, Low string
	Target    float64
}

// FPS shows the frame rate with its recent history.
func FPS(history []float64, o FPSOptions) ui.Element {
	c := ui.Current()
	_, hi := bounds("FPS", history)
	for _, v := range history {
		if v < 0 {
			panic(fmt.Sprintf("devtools: FPS rate %v is negative", v))
		}
	}
	if !finite(o.Target) || o.Target < 0 {
		panic(fmt.Sprintf("devtools: FPS target %v is not a positive rate", o.Target))
	}
	if o.Target == 0 {
		o.Target = 60
	}
	def(&o.Unit, "fps")
	def(&o.Low, "%d dropped")
	t := c.Theme()
	ink := func(v float64) s.Color {
		switch {
		case v >= o.Target*0.9:
			return s.Palette.Success
		case v >= o.Target*0.5:
			return s.Palette.Warning
		}
		return s.Palette.Danger
	}
	now := history[len(history)-1]
	dropped := 0
	for _, v := range history {
		if v < o.Target*0.9 {
			dropped++
		}
	}
	// Divide before the headroom factor so it cannot overflow.
	frac := func(v float64) float32 { return float32(v / max(hi, o.Target) / 1.15) }
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(4)), s.Align(s.Center), s.Padding(t.Space(4))).Role(ui.RoleStatus)
	root.Children(func() {
		ui.Column().Style(s.NoShrink(true)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			n := kit.Numeric(strconv.FormatFloat(math.Round(now), 'g', 4, 64)).Style(s.FontSize(t.Rem(2)), s.FontWeight(s.Bold), s.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			n.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return ink(now) }, ui.Snappy).Get))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Unit).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold))
			if dropped > 0 {
				// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Chip(fmt.Sprintf(o.Low, dropped), s.Palette.Warning).Style(s.Margin(t.Space(1), 0, 0, 0))
			}
		})
		// TODO(mygo 1.0): .Height(t.Space(18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		chart := ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Height(t.Space(18)))
		chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			n := len(history)
			w := r.W / float32(n)
			for i, v := range history {
				h := r.H * frac(v)
				gap := min(t.Space(0.5), w/4)
				p.Fill(ui.Rect{X: r.X + float32(i)*w + gap/2, Y: r.Y + r.H - h, W: w - gap, H: h}, ink(v).Alpha(0.75), t.Space(0.5))
			}
			ty := r.Y + r.H - r.H*frac(o.Target)
			p.Line(r.X, ty, r.X+r.W, ty, 1, s.Palette.TextMuted.Alpha(0.5))
		}))
	})
	return root
}

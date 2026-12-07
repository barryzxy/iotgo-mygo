package health

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CycleOptions word the ring; Period is bleeding days, default 5.
type CycleOptions struct {
	Title, Day, Next, Tomorrow string
	Phases                     [4]string
	Period                     int
}

// Cycle marks today on a ring of the cycle's days.
func Cycle(day, length int, o CycleOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Cycle")
	if o.Period == 0 {
		o.Period = 5
	}
	if length < 21 || length > 45 || day < 1 || day > length || o.Period < 2 || o.Period > 8 {
		panic(fmt.Sprintf("health: Cycle %q needs 21 to 45 days, a day within it and 2 to 8 period days", o.Title))
	}
	def(&o.Day, "Day %d")
	def(&o.Next, "Period in %d days")
	def(&o.Tomorrow, "Period tomorrow")
	for i, p := range [...]string{"Period", "Follicular", "Fertile", "Luteal"} {
		def(&o.Phases[i], p)
	}
	t := c.Theme()
	ovulation := length - 14
	phase := func(d int) int {
		switch {
		case d <= o.Period:
			return 0
		case d >= ovulation-5 && d <= ovulation+1:
			return 2
		case d < ovulation-5:
			return 1
		}
		return 3
	}
	inks := [4]s.Color{s.Palette.Danger, s.Palette.SurfaceHover, s.Palette.Success, t.SurfaceHover.Mix(t.Border, 0.5)}
	now := phase(day)
	ink := [4]s.Color{s.Palette.Danger, s.Palette.Accent, s.Palette.Success, s.Palette.Warning}[now]
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
		size := t.Space(44)
		wheel := ui.Box().Size(size, size).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		grow := wheel.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		at := wheel.AnimateTo("day", float32(day), ui.Smooth)
		wheel.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			w := size * 0.1
			cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w
			gap := float32(0.004)
			for d := 1; d <= length; d++ {
				a, b := float32(d-1)/float32(length), float32(d)/float32(length)
				if a >= grow {
					break
				}
				p.StrokePath(ring(cx, cy, rr).Trim(a+gap, min(b, grow)-gap), w, inks[phase(d)])
			}
			th := 2 * math.Pi * (float64(at) - 0.5) / float64(length)
			mx, my := cx+rr*float32(math.Sin(th)), cy-rr*float32(math.Cos(th))
			p.FillPath(ring(mx, my, w*0.75), s.Palette.Background)
			p.StrokePath(ring(mx, my, w*0.75), t.Space(0.5), ink)
		}))
		wheel.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.Day, day)).Style(s.FontSize(t.Rem(1.4)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(now)
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(o.Phases[now], ink), s.Transform{Scale: 0.7}, 0)
			})
		})
		left := length - day + 1
		next := fmt.Sprintf(o.Next, left)
		if left == 1 {
			next = o.Tomorrow
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(next).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
	})
	return root
}

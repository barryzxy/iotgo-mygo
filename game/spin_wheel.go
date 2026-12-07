package game

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpinWheelOptions word the wheel; Result takes the slice.
type SpinWheelOptions struct {
	Spin, Result string
	Rand         func(n int) int
}

// SpinWheel spins to a random slice; cue Tick per slice.
func SpinWheel(slices []string, picked *int, o SpinWheelOptions) ui.Element {
	c := ui.Current()
	def(&o.Spin, "Spin")
	n := len(slices)
	if picked == nil || n < 2 || n > 12 || *picked < -1 || *picked >= n {
		panic(fmt.Sprintf("game: SpinWheel %q needs 2 to 12 slices and a pick in range", o.Spin))
	}
	for _, s := range slices {
		if strings.TrimSpace(s) == "" {
			panic(fmt.Sprintf("game: SpinWheel %q has a blank slice", o.Spin))
		}
	}
	def(&o.Result, "Landed on %s")
	if o.Rand == nil {
		o.Rand = pick
	}
	t := c.Theme()
	step := 2 * math.Pi / float64(n)
	land := func(i int) float64 { return mod(-(float64(i)+0.5)*step, 2*math.Pi) }
	under := func(phi float64) int { return int(mod(-phi, 2*math.Pi)/step) % n }
	inks := []style.Color{style.Palette.Accent, style.Palette.Success, style.Palette.Warning, style.Palette.Danger, t.Accent.Mix(t.Danger, 0.5), t.Success.Mix(t.Accent, 0.5)}
	ink := func(i int) style.Color {
		if i == n-1 && n%len(inks) == 1 {
			return inks[2]
		}
		return inks[i%len(inks)]
	}
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Gap(t.Space(4)), style.Padding(t.Space(5), t.Space(4)), style.Align(style.Center)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	spins := ui.Local(root, "spins", func() int { return 0 })
	angle := ui.Local(root, "angle", func() float64 {
		if *picked >= 0 {
			return land(*picked)
		}
		return 0
	})
	from := ui.Local(root, "from", func() float64 { return *angle })
	last := ui.Local(root, "last", func() int { return under(*angle) })
	seen := ui.Local(root, "seen", func() [2]int { return [2]int{*picked, n} })
	// A new pick or count turns the wheel there.
	if *seen != [2]int{*picked, n} {
		if *picked >= 0 {
			*angle = land(*picked)
		}
		*from, *last, *seen = *angle, under(*angle), [2]int{*picked, n}
	}
	spinning := false
	root.Children(func() {
		size := t.Space(60)
		wheel := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true)).Key(*spins)
		phi := *angle
		if *spins > 0 {
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			u := float64(wheel.Keyframes("spin", []ui.Keyframe{{Value: 0}, {At: 3 * time.Second, Value: 1}}))
			phi = *from + (*angle-*from)*(1-math.Pow(1-u, 3))
			spinning = u < 1 && *from != *angle
			if at := under(phi); spinning && at != *last {
				*last = at
				sound.Play(sound.Tick)
			}
		}
		wheel.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-t.Space(1)
			for i := range n {
				a := float64(i)*step + phi
				p.FillPath(wedge(cx, cy, rr, a, a+step), ink(i).Alpha(0.85))
			}
			p.StrokePath(ring(cx, cy, rr), t.Space(0.75), style.Palette.Background)
			p.FillPath(ring(cx, cy, t.Space(4)), style.Palette.Background)
			p.FillPath(ring(cx, cy, t.Space(2.5)), style.Palette.Text)
			var tip ui.Path
			tip.MoveTo(cx-t.Space(2.5), r.Y).LineTo(cx+t.Space(2.5), r.Y).LineTo(cx, r.Y+t.Space(5))
			p.FillPath(tip.Close(), style.Palette.Text)
		}))
		wheel.Children(func() {
			for i, s := range slices {
				mid := (float64(i)+0.5)*step + phi
				w := t.Space(18)
				x := size/2 + 0.6*size/2*float32(math.Sin(mid))
				y := size/2 - 0.6*size/2*float32(math.Cos(mid))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Left(x - w/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Top(y - t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(s).Style(style.FontSize(t.Rem(0.68)), style.FontWeight(style.Bold), style.TextColor(style.Palette.AccentText), style.Position(style.Absolute), style.Left(x-w/2), style.Top(y-t.Space(2)), style.Width(w), style.TextAlign(style.Center), style.SingleLine(true))
			}
		})
		c.Key("result")
		text := ""
		if *picked >= 0 {
			text = fmt.Sprintf(o.Result, slices[*picked])
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		res := ui.Text(text).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.NoShrink(true))
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		res.Style(ui.LiveOpacity(res.AnimateTo("shown", unit(*picked >= 0 && !spinning), ui.Smooth)))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(o.Spin).Style(style.Padding(t.Space(2), t.Space(5)), style.Radius(999), style.NoShrink(true)).Disabled(spinning))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.AccentHover, unit(b.Hovered())) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.AccentText))
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
				glyph("rotate-ccw", 16)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Spin).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		b.OnClick(func() {
			if !spinning {
				i := o.Rand(n)
				if i < 0 || i >= n {
					panic(fmt.Sprintf("game: SpinWheel %q Rand gave %d for %d slices", o.Spin, i, n))
				}
				*from = mod(*angle, 2*math.Pi)
				to := land(i)
				for to < *from+8*math.Pi {
					to += 2 * math.Pi
				}
				*angle, *picked, *last, *seen = to, i, under(*from), [2]int{i, n}
				*spins++
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("SpinWheel", "spun", "slice", i)
			}
		})
	})
	return root
}

// mod is a non-negative remainder.
func mod(a, b float64) float64 {
	r := math.Mod(a, b)
	if r < 0 {
		r += b
	}
	return r
}

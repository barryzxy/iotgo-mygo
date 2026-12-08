package home

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThermostatOptions set the range; zero means default.
type ThermostatOptions struct {
	Min, Max, Step                                    float64
	Unit, Now, Heating, Cooling, Idle, Warmer, Cooler string
}

// Thermostat dials a target temperature; cue Tick.
func Thermostat(name string, target *float64, current float64, o ThermostatOptions) ui.Element {
	c := ui.Current()
	if o.Min == 0 && o.Max == 0 {
		o.Min, o.Max = 10, 30
	}
	if o.Step == 0 {
		o.Step = 0.5
	}
	if strings.TrimSpace(name) == "" || target == nil || !(o.Max > o.Min) || math.IsInf(o.Max-o.Min, 0) ||
		!(o.Step > 0 && o.Step <= o.Max-o.Min && (o.Max-o.Min)/o.Step <= 1e6) {
		panic(fmt.Sprintf("home: Thermostat %q needs a target and a finite range with a step of at most 1e6 per range", name))
	}
	if !(*target >= o.Min && *target <= o.Max) || !(current >= -60 && current <= 60) {
		panic(fmt.Sprintf("home: Thermostat %q target %v must sit in %v..%v, current in -60..60", name, *target, o.Min, o.Max))
	}
	def(&o.Unit, "°C")
	def(&o.Now, "Now %s°")
	def(&o.Heating, "Heating")
	def(&o.Cooling, "Cooling")
	def(&o.Idle, "Idle")
	def(&o.Warmer, "Warmer")
	def(&o.Cooler, "Cooler")
	t := ui.Untrack(c.Theme)
	targetSig := ptr(target)
	deg := func(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }
	// The mode follows the target against the (static) current reading.
	modeOf := func() (label, mark string, ink s.Color) {
		switch {
		case targetSig.Get() > current+0.25:
			return o.Heating, "flame", s.Palette.Danger
		case targetSig.Get() < current-0.25:
			return o.Cooling, "snowflake", s.Palette.Accent
		}
		return o.Idle, "pause", s.Palette.TextMuted
	}
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(name).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			// The chip re-makes itself whenever the mode changes, keeping its swap animation.
			ui.Dynamic(func() {
				mode, mark, ink := modeOf()
				chip := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(ink.Alpha(0.12)), s.TextColor(ink))
				kit.Arrive(chip, s.Transform{Scale: 0.8}, 0).Children(func() {
					glyph(mark, 12)
					ui.Text(mode).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
		})
		size := t.Space(44)
		dial := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
		k := ui.AnimateTo(func() float32 { return float32((targetSig.Get() - o.Min) / (o.Max - o.Min)) }, ui.Smooth)
		grow := ui.Keyframes([]ui.Keyframe{
			{At: 0, Value: 0},
			{At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
		})
		col := ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.Danger, k.Peek()) }, ui.Snappy)
		dial.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			w := t.Space(3)
			cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w
			p.StrokePath(arc(cx, cy, rr, -135, 135), w, s.Palette.SurfaceHover)
			end := -135 + 270*k.Get()*grow.Get()
			if end > -134 {
				p.StrokePath(arc(cx, cy, rr, -135, end), w, col.Get())
			}
			a := float64(end) * math.Pi / 180
			kx, ky := cx+rr*float32(math.Sin(a)), cy-rr*float32(math.Cos(a))
			p.FillPath(ring(kx, ky, w*0.9), s.Palette.Background)
			p.StrokePath(ring(kx, ky, w*0.9), t.Space(0.5), col.Get())
		}))
		dial.Children(func() {
			ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(0.5))).Children(func() {
				ui.Row().Style(s.Align(s.Start), s.Gap(t.Space(0.5))).Children(func() {
					kit.Numeric(func() string { return deg(targetSig.Get()) }).
						Style(s.FontSize(t.Rem(2.2)), s.FontWeight(s.Bold), s.NoShrink(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
					kit.Muted(o.Unit).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
				kit.Muted(fmt.Sprintf(o.Now, deg(current))).Style(s.FontSize(t.Rem(0.74)), s.NoShrink(true))
			})
		})
		ui.Row().Style(s.Gap(t.Space(6)), s.Align(s.Center)).Children(func() {
			// nextStep walks the quantised ladder from the current target; the ends stay reachable.
			nextStep := func(up bool) (float64, bool) {
				k := (targetSig.Get() - o.Min) / o.Step
				n := math.Ceil(k-1e-9) - 1
				if up {
					n = math.Floor(k+1e-9) + 1
				}
				next := math.Max(o.Min, math.Min(o.Max, o.Min+n*o.Step))
				return next, next != targetSig.Get()
			}
			step := func(label, mark string, up bool) {
				b := round(label, mark, t.Space(11), s.Palette.SurfaceHover, s.Palette.Text).Key(label)
				b.Disabled(func() bool { _, ok := nextStep(up); return !ok })
				b.OnClick(func() {
					if next, ok := nextStep(up); ok {
						targetSig.Set(next)
						root.SetChanged()
						sound.Play(sound.Tick)
						kit.Log("Thermostat", "target", "tenths", int(math.Round(next*10)))
					}
				})
			}
			step(o.Cooler, "minus", false)
			step(o.Warmer, "plus", true)
		})
	})
	return root
}

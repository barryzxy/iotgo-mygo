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
	t := c.Theme()
	deg := func(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }
	mode, mark, ink := o.Idle, "pause", s.Palette.TextMuted
	switch {
	case *target > current+0.25:
		mode, mark, ink = o.Heating, "flame", s.Palette.Danger
	case *target < current-0.25:
		mode, mark, ink = o.Cooling, "snowflake", s.Palette.Accent
	}
	share := float32((*target - o.Min) / (o.Max - o.Min))
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(name).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(mode)
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			chip := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(ink.Alpha(0.12)), s.TextColor(ink))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(chip, s.Transform{Scale: 0.8}, 0).Children(func() {
				glyph(mark, 12)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(mode).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		size := t.Space(44)
		dial := ui.Box().Size(size, size).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		k := dial.AnimateTo("share", share, ui.Smooth)
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		grow := dial.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		col := dial.AnimateColor("ink", t.Accent.Mix(t.Danger, share), ui.Snappy)
		dial.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			w := t.Space(3)
			cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w
			p.StrokePath(arc(cx, cy, rr, -135, 135), w, s.Palette.SurfaceHover)
			end := -135 + 270*k*grow
			if end > -134 {
				p.StrokePath(arc(cx, cy, rr, -135, end), w, col)
			}
			a := float64(end) * math.Pi / 180
			kx, ky := cx+rr*float32(math.Sin(a)), cy-rr*float32(math.Cos(a))
			p.FillPath(ring(kx, ky, w*0.9), s.Palette.Background)
			p.StrokePath(ring(kx, ky, w*0.9), t.Space(0.5), col)
		}))
		dial.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Align(s.Start), s.Gap(t.Space(0.5))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(2.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(deg(*target)).Style(s.FontSize(t.Rem(2.2)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Unit).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(o.Now, deg(current))).Style(s.FontSize(t.Rem(0.74)), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(6)), s.Align(s.Center)).Children(func() {
			step := func(label, mark string, up bool) {
				// Steps count from Min; the ends stay reachable.
				k := (*target - o.Min) / o.Step
				n := math.Ceil(k-1e-9) - 1
				if up {
					n = math.Floor(k+1e-9) + 1
				}
				next := math.Max(o.Min, math.Min(o.Max, o.Min+n*o.Step))
				ok := next != *target
				c.Key(label)
				b := round(label, mark, t.Space(11), s.Palette.SurfaceHover, s.Palette.Text).Disabled(!ok)
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && ok {
					*target = next
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("Thermostat", "target", "tenths", int(math.Round(*target*10)))
				}
			}
			step(o.Cooler, "minus", false)
			step(o.Warmer, "plus", true)
		})
	})
	return root
}

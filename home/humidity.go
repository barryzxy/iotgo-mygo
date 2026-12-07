package home

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HumidityOptions set the comfort band; zero means default.
type HumidityOptions struct {
	Title, Room, Unit, Dry, Comfortable, Humid string
	Low, High                                  float64
}

// Humidity gauges relative humidity against a comfort band.
func Humidity(percent float64, o HumidityOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Humidity")
	def(&o.Unit, "%")
	def(&o.Dry, "Dry")
	def(&o.Comfortable, "Comfortable")
	def(&o.Humid, "Humid")
	if o.Low == 0 && o.High == 0 {
		o.Low, o.High = 40, 60
	}
	if !(percent >= 0 && percent <= 100) || !(o.Low >= 0 && o.Low < o.High && o.High <= 100) {
		panic(fmt.Sprintf("home: Humidity %q needs 0 to 100 percent and a band inside it", o.Title))
	}
	t := c.Theme()
	state, ink := o.Comfortable, s.Palette.Success
	switch {
	case percent < o.Low:
		state, ink = o.Dry, s.Palette.Warning
	case percent > o.High:
		state, ink = o.Humid, s.Palette.Accent
	}
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("droplets", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(1)), s.Padding(t.Space(3), t.Space(3), t.Space(4), t.Space(3))).Children(func() {
			w, h := t.Space(48), t.Space(26)
			gauge := ui.Box().Size(w, h).Style(s.NoShrink(true))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			grow := gauge.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			k := grow * gauge.AnimateTo("share", float32(percent/100), ui.Smooth)
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			col := gauge.AnimateColor("ink", ink, ui.Snappy)
			gauge.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				sw := t.Space(2.5)
				cx, cy := r.X+r.W/2, r.Y+r.H-sw/2
				rr := min(r.W/2, r.H) - sw
				p.StrokePath(arc(cx, cy, rr, -90, 90), sw, s.Palette.SurfaceHover)
				p.StrokePath(arc(cx, cy, rr, float32(-90+180*o.Low/100), float32(-90+180*o.High/100)), sw, s.Palette.Success.Alpha(0.35))
				a := float64(-90+180*k) * math.Pi / 180
				var needle ui.Path
				needle.MoveTo(cx, cy).LineTo(cx+(rr-sw)*float32(math.Sin(a)), cy-(rr-sw)*float32(math.Cos(a)))
				p.StrokePath(&needle, t.Space(0.75), col)
				p.FillPath(ring(cx, cy, t.Space(1.25)), col)
			}))
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Align(s.Start), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprint(int(math.Round(percent)))).Style(s.FontSize(t.Rem(1.8)), s.FontWeight(s.Bold), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Unit).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
			})
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(state)
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			chip := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2.5)), s.Radius(999), s.Background(ink.Alpha(0.12)), s.TextColor(ink))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(chip, s.Transform{Scale: 0.8}, 0).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(state).Style(s.FontSize(t.Rem(0.76)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			if o.Room != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Room).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true))
			}
		})
	})
	return root
}

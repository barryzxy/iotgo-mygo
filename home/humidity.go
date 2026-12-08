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
	t := ui.Untrack(c.Theme)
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
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(1)), s.Padding(t.Space(3), t.Space(3), t.Space(4), t.Space(3))).Children(func() {
			w, h := t.Space(48), t.Space(26)
			gauge := ui.Box().Style(s.Width(w), s.Height(h)).Style(s.NoShrink(true))
			// grow sweeps the gauge in on mount; share settles at the reading.
			grow := ui.Keyframes([]ui.Keyframe{
				{At: 0, Value: 0},
				{At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
			})
			share := ui.AnimateTo(func() float32 { return float32(percent / 100) }, ui.Smooth)
			gauge.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				k := grow.Get() * share.Get()
				sw := t.Space(2.5)
				cx, cy := r.X+r.W/2, r.Y+r.H-sw/2
				rr := min(r.W/2, r.H) - sw
				p.StrokePath(arc(cx, cy, rr, -90, 90), sw, s.Palette.SurfaceHover)
				p.StrokePath(arc(cx, cy, rr, float32(-90+180*o.Low/100), float32(-90+180*o.High/100)), sw, s.Palette.Success.Alpha(0.35))
				a := float64(-90+180*k) * math.Pi / 180
				var needle ui.Path
				needle.MoveTo(cx, cy).LineTo(cx+(rr-sw)*float32(math.Sin(a)), cy-(rr-sw)*float32(math.Cos(a)))
				p.StrokePath(&needle, t.Space(0.75), ink)
				p.FillPath(ring(cx, cy, t.Space(1.25)), ink)
			}))
			ui.Row().Style(s.Align(s.Start), s.Gap(t.Space(0.5))).Children(func() {
				kit.Numeric(fmt.Sprint(int(math.Round(percent)))).Style(s.FontSize(t.Rem(1.8)), s.FontWeight(s.Bold), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
				kit.Muted(o.Unit).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
			})
			chip := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2.5)), s.Radius(999), s.Background(ink.Alpha(0.12)), s.TextColor(ink)).Key(state)
			kit.Arrive(chip, s.Transform{Scale: 0.8}, 0).Children(func() {
				ui.Text(state).Style(s.FontSize(t.Rem(0.76)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			if o.Room != "" {
				kit.Muted(o.Room).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true))
			}
		})
	})
	return root
}

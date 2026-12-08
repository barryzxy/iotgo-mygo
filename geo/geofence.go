package geo

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GeofenceOptions word the fence; radii run Min to Max meters.
type GeofenceOptions struct {
	Label          string
	Min, Max, Step float64
	Imperial       bool
	Units          Units
}

// Geofence sizes a radius with a slider; cue Tick. radius is a signal because the
// slider edits it and the map circle follows it.
func Geofence(center Point, radius *ui.Signal[float64], o GeofenceOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "Radius")
	if o.Min == 0 {
		o.Min = 100
	}
	if o.Max == 0 {
		o.Max = 2000
	}
	if o.Step == 0 {
		o.Step = 50
	}
	o.Units.fill()
	if !(o.Min > 0 && o.Max > o.Min && o.Max <= 1e6 && o.Step > 0 && o.Step <= o.Max-o.Min && (o.Max-o.Min)/o.Step <= 1e4) {
		panic(fmt.Sprintf("geo: Geofence %q needs 0 < Min < Max <= 1,000 km and 1 to 10,000 steps", o.Label))
	}
	if radius == nil || !(radius.Peek() >= o.Min && radius.Peek() <= o.Max) {
		panic(fmt.Sprintf("geo: Geofence %q needs a radius from %v to %v", o.Label, o.Min, o.Max))
	}
	valid("Geofence", o.Label, center)
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile("locate-fixed", s.Palette.Accent, t.Space(9))
			ui.Text(o.Label).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			kit.Numeric(func() string { return span(radius.Get(), o.Imperial, o.Units) }).
				Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
		})
		m := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(48)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Key("map")
		// The circle eases to whatever the slider holds, so the fence grows instead of
		// jumping when the value is dragged.
		rr := ui.AnimateTo(func() float32 { return float32(radius.Get()) }, ui.Smooth)
		// A Draw does not track signals, so the growing fence asks for its own frames.
		ui.Watch(rr.Get, func(_, _ float32) { m.Repaint() })
		m.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			// The largest fence fills 45% of the shorter side.
			k := float64(min(r.W, r.H)) * 0.45 / (o.Max / metersPerDegree)
			zoom := math.Log2(k * 360 / 256)
			terrain(p, r, t, center, zoom)
			x, y := project(center, center, zoom, r)
			px := float32(float64(rr.Peek()) / metersPerDegree * k)
			var fence ui.Path
			fence.Circle(x, y, px)
			p.FillPath(&fence, s.Palette.Accent.Alpha(0.16))
			p.StrokePath(&fence, t.Space(0.5), s.Palette.Accent)
			pin(p, x, y, t.Space(3.5), s.Palette.Accent, s.Palette.Background)
		}))
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			kit.Muted(span(o.Min, o.Imperial, o.Units)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true), s.MaxWidth(t.Space(16)), s.SingleLine(true))
			sl := ui.Slider(radius, o.Min, o.Max).Step(o.Step).Label(o.Label)
			sl.OnChange(func() {
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("Geofence", "radius", "meters", int(math.Round(radius.Get())))
			})
			sl.Style(s.Grow(1), s.MinWidth(0))
			kit.Muted(span(o.Max, o.Imperial, o.Units)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true), s.MaxWidth(t.Space(16)), s.SingleLine(true))
		}).Key("slider")
	})
}

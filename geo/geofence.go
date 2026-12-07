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

// Geofence sizes a radius with a slider; cue Tick.
func Geofence(center Point, radius *float64, o GeofenceOptions) ui.Element {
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
	if radius == nil || !(*radius >= o.Min && *radius <= o.Max) {
		panic(fmt.Sprintf("geo: Geofence %q needs a radius from %v to %v", o.Label, o.Min, o.Max))
	}
	valid("Geofence", o.Label, center)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile("locate-fixed", s.Palette.Accent, t.Space(9))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Label).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(span(*radius, o.Imperial, o.Units)).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
		})
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("map")
		// TODO(mygo 1.0): .Height(t.Space(48)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		m := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(48)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		rr := m.AnimateTo("radius", float32(*radius), ui.Smooth)
		m.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			// The largest fence fills 45% of the shorter side.
			k := float64(min(r.W, r.H)) * 0.45 / (o.Max / metersPerDegree)
			zoom := math.Log2(k * 360 / 256)
			terrain(p, r, t, center, zoom)
			x, y := project(center, center, zoom, r)
			px := float32(float64(rr) / metersPerDegree * k)
			var fence ui.Path
			fence.Circle(x, y, px)
			p.FillPath(&fence, s.Palette.Accent.Alpha(0.16))
			p.StrokePath(&fence, t.Space(0.5), s.Palette.Accent)
			pin(p, x, y, t.Space(3.5), s.Palette.Accent, s.Palette.Background)
		}))
		c.Key("slider")
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(span(o.Min, o.Imperial, o.Units)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true), s.MaxWidth(t.Space(16)), s.SingleLine(true))
			sl := ui.Slider(radius, o.Min, o.Max).Step(o.Step).Label(o.Label).Style(s.Grow(1), s.MinWidth(0))
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if sl.Changed() {
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("Geofence", "radius", "meters", int(math.Round(*radius)))
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(span(o.Max, o.Imperial, o.Units)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true), s.MaxWidth(t.Space(16)), s.SingleLine(true))
		})
	})
}

package geo

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Point is a place in degrees.
type Point struct{ Lat, Lng float64 }

// View is a map's center and zoom.
type View struct {
	Center Point
	Zoom   float64
}

// MapPin is a named place painted on a map.
type MapPin struct {
	Name string
	At   Point
}

// MapCanvasOptions size and word the map; zoom 10 to 18.
type MapCanvasOptions struct {
	Label, ZoomIn, ZoomOut string
	Height                 float32
	MinZoom, MaxZoom       float64
	Units                  Units
}

// // MapCanvas is a drawn map; drag pans; cue Tick. view is a signal
// // because the map writes it as it pans and zooms, and 1.0 only
// // follows what it can watch.
func MapCanvas(view *ui.Signal[View], pins []MapPin, o MapCanvasOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "Map")
	def(&o.ZoomIn, "Zoom in")
	def(&o.ZoomOut, "Zoom out")
	if o.Height == 0 {
		o.Height = 64
	}
	if o.MinZoom == 0 {
		o.MinZoom = 10
	}
	if o.MaxZoom == 0 {
		o.MaxZoom = 18
	}
	o.Units.fill()
	start := View{}
	if view != nil {
		start = view.Peek()
	}
	if view == nil || !(o.MinZoom >= 3 && o.MinZoom < o.MaxZoom && o.MaxZoom <= 20) || !(start.Zoom >= o.MinZoom && start.Zoom <= o.MaxZoom) {
		panic(fmt.Sprintf("geo: MapCanvas %q needs a view zoomed within 3 <= MinZoom < MaxZoom <= 20", o.Label))
	}
	valid("MapCanvas", o.Label, start.Center)
	names := make([]string, len(pins))
	for i, m := range pins {
		valid("MapCanvas", m.Name, m.At)
		names[i] = m.Name
	}
	unique("MapCanvas", names)
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(o.Height)), s.Radius(t.Radius*1.5), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Cursor(s.CursorGrab)).Role(ui.RoleGroup).Label(o.Label)
	kit.Arrive(root, s.Transform{Scale: 0.98}, 0)
	// Panning reads the moves a press makes on the map, so where the pointer last
	// stood is kept here and each step is taken from it; 1.0 hands no delta.
	var aim ui.Point
	held := false
	root.OnPointer(func(e ui.PointerEvent) {
		switch e.Kind {
		case ui.PointerPress:
			held, aim = true, ui.Point{X: e.X, Y: e.Y}
		case ui.PointerMove:
			if !held {
				return
			}
			dx, dy := e.X-aim.X, e.Y-aim.Y
			aim = ui.Point{X: e.X, Y: e.Y}
			v := view.Get()
			k := scale(v.Zoom)
			lat := min(85, max(-85, v.Center.Lat+float64(dy)/k))
			lng := wrap(v.Center.Lng - float64(dx)/(k*math.Cos(v.Center.Lat*math.Pi/180)))
			if moved := (Point{lat, lng}); moved != v.Center {
				view.Set(View{Center: moved, Zoom: v.Zoom})
				root.SetChanged()
				kit.Log("MapCanvas", "panned")
			}
		default:
			held = false
		}
	})
	// The zoom eases toward the view's, whoever wrote it; the terrain follows.
	zoom := ui.AnimateTo(func() float32 { return float32(view.Get().Zoom) }, ui.Smooth)
	//// A Draw tracks nothing, so both a settling zoom and a pan ask
	//// for their frames.
	ui.Watch(zoom.Get, func(_, _ float32) { root.Repaint() })
	ui.Watch(view.Get, func(_, _ View) { root.Repaint() })
	root.Draw(kit.Inside(t.Radius*1.5, func(p *ui.Painter, r ui.Rect) {
		center := view.Get().Center
		terrain(p, r, t, center, float64(zoom.Peek()))
		for _, m := range pins {
			x, y := project(center, m.At, float64(zoom.Peek()), r)
			pin(p, x, y, t.Space(3), s.Palette.Danger, s.Palette.Background)
		}
	}))
	// The scale bar spans a round distance under 96 DIP, measured at the zoom shown.
	step := func(z float32) (long, dip float64) {
		mpp := metersPerDegree / scale(float64(z))
		long = 10.0
		for _, n := range []float64{20, 50, 100, 200, 500, 1000, 2000, 5000, 10000, 20000, 50000} {
			if n/mpp <= float64(t.Space(24)) {
				long = n
			}
		}
		return long, long / mpp
	}
	root.Children(func() {
		ui.Column().Style(s.Position(s.Absolute), s.Top(t.Space(2)), s.Right(t.Space(2)), s.Gap(t.Space(1))).Children(func() {
			for i, delta := range [2]float64{1, -1} {
				label, mark := o.ZoomIn, "plus"
				if i == 1 {
					label, mark = o.ZoomOut, "minus"
				}
				next := func() float64 {
					return min(o.MaxZoom, max(o.MinZoom, view.Get().Zoom+delta))
				}
				b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
					Border)).Disabled(func() bool { return next() == view.Get().Zoom }))
				hot := hover(b)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(hot.Get())) }, ui.Snappy).Get), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.1)})).
					Children(func() { glyph(mark, 16) })
				b.OnClick(func() {
					v := view.Get()
					if next() != v.Zoom {
						view.Set(View{Center: v.Center, Zoom: next()})
						root.SetChanged()
						sound.Play(sound.Tick)
						kit.Log("MapCanvas", "zoomed", "zoom", next())
					}
				})
			}
		}).Key("zoom")
		ui.Column().Style(s.Position(s.Absolute), s.Left(t.Space(2)), s.Bottom(t.Space(2)), s.Gap(t.Space(0.5)), s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius), s.Background(s.Palette.
			Background.Alpha(0.85))).Children(func() {
			kit.Numeric(func() string { long, _ := step(zoom.Get()); return span(long, false, o.Units) }).
				Style(s.FontSize(t.Rem(0.66)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true))
			ui.Box().Style(s.Height(t.Space(0.75)), s.Radius(999), s.Background(s.Palette.Text), s.Width(func() float32 { _, dip := step(zoom.Get()); return float32(dip) }))
		}).Key("scale")
	})
	return root
}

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

// MapCanvas is a drawn map; drag pans; cue Tick.
func MapCanvas(view *View, pins []MapPin, o MapCanvasOptions) ui.Element {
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
	if view == nil || !(o.MinZoom >= 3 && o.MinZoom < o.MaxZoom && o.MaxZoom <= 20) || !(view.Zoom >= o.MinZoom && view.Zoom <= o.MaxZoom) {
		panic(fmt.Sprintf("geo: MapCanvas %q needs a view zoomed within 3 <= MinZoom < MaxZoom <= 20", o.Label))
	}
	valid("MapCanvas", o.Label, view.Center)
	names := make([]string, len(pins))
	for i, m := range pins {
		valid("MapCanvas", m.Name, m.At)
		names[i] = m.Name
	}
	unique("MapCanvas", names)
	t := c.Theme()
	// TODO(mygo 1.0): .Height(t.Space(o.Height)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(o.Height)), s.Radius(t.Radius*1.5), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Cursor(s.CursorGrab)).Role(ui.RoleGroup).Label(o.Label)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.98}, 0)
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	if dx, dy, held := root.Dragged(); held && (dx != 0 || dy != 0) {
		k := scale(view.Zoom)
		lat := min(85, max(-85, view.Center.Lat+float64(dy)/k))
		lng := wrap(view.Center.Lng - float64(dx)/(k*math.Cos(view.Center.Lat*math.Pi/180)))
		if moved := (Point{lat, lng}); moved != view.Center {
			view.Center = moved
			root.SetChanged()
			kit.Log("MapCanvas", "panned")
		}
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	zoom := root.AnimateTo("zoom", float32(view.Zoom), ui.Smooth)
	center := view.Center
	root.Draw(kit.Inside(t.Radius*1.5, func(p *ui.Painter, r ui.Rect) {
		terrain(p, r, t, center, float64(zoom))
		for _, m := range pins {
			x, y := project(center, m.At, float64(zoom), r)
			pin(p, x, y, t.Space(3), s.Palette.Danger, s.Palette.Background)
		}
	}))
	root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("zoom")
		// TODO(mygo 1.0): .Top(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Right(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Position(s.Absolute), s.Top(t.Space(2)), s.Right(t.Space(2)), s.Gap(t.Space(1))).Children(func() {
			for i, step := range [2]float64{1, -1} {
				label, mark := o.ZoomIn, "plus"
				if i == 1 {
					label, mark = o.ZoomOut, "minus"
				}
				next := min(o.MaxZoom, max(o.MinZoom, view.Zoom+step))
				b := kit.Press(ui.ButtonBase().Label(label).Size(t.Space(8), t.Space(8)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
					Border)).Disabled(next == view.Zoom))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy))
				// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
				b.Shadow(0, 1, 3, 0, kit.Shade(0.1)).Children(func() { glyph(mark, 16) })
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && next != view.Zoom {
					view.Zoom = next
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("MapCanvas", "zoomed", "zoom", next)
				}
			}
		})
		// The scale bar spans a round distance under 96 DIP.
		mpp := metersPerDegree / scale(view.Zoom)
		long := 10.0
		for _, n := range []float64{20, 50, 100, 200, 500, 1000, 2000, 5000, 10000, 20000, 50000} {
			if n/mpp <= float64(t.Space(24)) {
				long = n
			}
		}
		c.Key("scale")
		// TODO(mygo 1.0): .Left(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Bottom(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Bottom(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Background.Alpha(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Position(s.Absolute), s.Left(t.Space(2)), s.Bottom(t.Space(2)), s.Gap(t.Space(0.5)), s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius), s.Background(s.Palette.
			Background.Alpha(0.85))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(span(long, false, o.Units)).Style(s.FontSize(t.Rem(0.66)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			// TODO(mygo 1.0): .Height(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bar := ui.Box().Style(s.Height(t.Space(0.75)), s.Radius(999), s.Background(s.Palette.Text))
			// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
			bar.Width(bar.AnimateTo("w", float32(long/mpp), ui.Smooth))
		})
	})
	return root
}

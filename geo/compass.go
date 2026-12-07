package geo

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CompassOptions word the compass; Points run from N clockwise.
type CompassOptions struct {
	Label, Degrees string
	Points         [8]string
}

// Compass is a dial; its needle turns the short way.
func Compass(heading float64, o CompassOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "Heading")
	def(&o.Degrees, "%d°")
	for i, d := range [8]string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"} {
		def(&o.Points[i], d)
	}
	if math.IsNaN(heading) || math.IsInf(heading, 0) {
		panic(fmt.Sprintf("geo: Compass %q needs a finite heading, got %v", o.Label, heading))
	}
	h := math.Mod(math.Mod(heading, 360)+360, 360)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleGroup).Label(o.Label)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.92}, 0)
	// shown is unwrapped, so 350 to 10 turns 20 degrees.
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	shown := ui.Local(root, "shown", func() float64 { return h })
	d := math.Mod(h-*shown, 360)
	if d > 180 {
		d -= 360
	} else if d < -180 {
		d += 360
	}
	*shown += d
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	angle := root.AnimateTo("needle", float32(*shown), ui.Smooth)
	size := t.Space(40)
	return root.Children(func() {
		dial := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true), s.Radius(999), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.08)}))
		dial.Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2
			for i := range 36 {
				a := float64(i) * 10 * math.Pi / 180
				in := rad - t.Space(1.5)
				if i%9 == 0 {
					in = rad - t.Space(3)
				}
				var tick ui.Path
				tick.MoveTo(cx+in*float32(math.Sin(a)), cy-in*float32(math.Cos(a))).
					LineTo(cx+(rad-t.Space(0.5))*float32(math.Sin(a)), cy-(rad-t.Space(0.5))*float32(math.Cos(a)))
				p.StrokePath(&tick, 1, s.Palette.TextMuted.Alpha(0.5))
			}
			a := float64(angle) * math.Pi / 180
			sin, cos := float32(math.Sin(a)), float32(math.Cos(a))
			at := func(along, across float32) (float32, float32) {
				return cx + along*sin + across*cos, cy - along*cos + across*sin
			}
			needle := func(tip float32, ink s.Color) {
				var half ui.Path
				x0, y0 := at(tip, 0)
				x1, y1 := at(0, t.Space(2))
				x2, y2 := at(0, -t.Space(2))
				half.MoveTo(x0, y0).LineTo(x1, y1).LineTo(x2, y2).Close()
				p.FillPath(&half, ink)
			}
			needle(rad*0.62, s.Palette.Danger)
			needle(-rad*0.62, s.Palette.TextMuted.Alpha(0.6))
			var hub ui.Path
			p.FillPath(hub.Circle(cx, cy, t.Space(1.5)), s.Palette.Text)
		})
		dial.Children(func() {
			for i, xy := range [4][2]float32{{0.5, 0.2}, {0.8, 0.5}, {0.5, 0.8}, {0.2, 0.5}} {
				w := t.Space(6)
				ink := s.Palette.TextMuted
				if i == 0 {
					ink = s.Palette.Danger
				}
				// TODO(mygo 1.0): .Left(size*xy[0] - w/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Top(size*xy[1] - w/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Position(s.Absolute), s.Left(size*xy[0]-w/2), s.Top(size*xy[1]-w/2), s.Align(s.Center), s.Justify(s.Center)).Style(s.Width(w), s.Height(w)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Points[i*2]).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true), s.SingleLine(true))
				})
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(1.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Degrees, int(math.Round(h))%360)).Style(s.FontSize(t.Rem(1.3)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Points[int(math.Round(h/45))%8]).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger), s.NoShrink(true), s.MaxWidth(t.Space(16)), s.SingleLine(true)).
				ContentTransition(ui.ContentTransition{})
		})
	})
}

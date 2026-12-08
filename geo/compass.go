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

// Compass is a dial; its needle turns the short way. The heading is any
// ui.FloatValue, so a literal, a getter, a signal or an async all drive it and
// the needle follows a changing one.
func Compass[V ui.FloatValue](heading V, o CompassOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "Heading")
	def(&o.Degrees, "%d°")
	for i, d := range [8]string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"} {
		def(&o.Points[i], d)
	}
	read := kit.ReadNum(heading)
	if h := read(); math.IsNaN(h) || math.IsInf(h, 0) {
		panic(fmt.Sprintf("geo: Compass %q needs a finite heading, got %v", o.Label, h))
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleGroup).Label(o.Label)
	kit.Arrive(root, s.Transform{Scale: 0.92}, 0)
	//// shown is unwrapped, so 350 to 10 turns 20 degrees: it has to
	//// outlive a single run of the view, which in 1.0 happens once, so
	//// it rides on Watch's closure rather than on a Local store.
	var shown float64
	needle := ui.NewAnimated(0, ui.Smooth)
	ui.Watch(read, func(h, _ float64) {
		// A heading that goes bad after the mount holds the last needle instead of
		// poisoning the frame: a panic here would take the window down mid-motion.
		if math.IsNaN(h) || math.IsInf(h, 0) {
			return
		}
		d := math.Mod(norm(h)-shown, 360)
		if d > 180 {
			d -= 360
		} else if d < -180 {
			d += 360
		}
		shown += d
		needle.Set(float32(shown))
	})
	size := t.Space(40)
	return root.Children(func() {
		dial := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true), s.Radius(999), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.08)}))
		// A Draw does not track signals, so the turning needle asks for its own
		// frames until it rests and paints whatever angle it has reached.
		ui.Watch(needle.Get, func(_, _ float32) { dial.Repaint() })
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
			a := float64(needle.Peek()) * math.Pi / 180
			sin, cos := float32(math.Sin(a)), float32(math.Cos(a))
			at := func(along, across float32) (float32, float32) {
				return cx + along*sin + across*cos, cy - along*cos + across*sin
			}
			blade := func(tip float32, ink s.Color) {
				var half ui.Path
				x0, y0 := at(tip, 0)
				x1, y1 := at(0, t.Space(2))
				x2, y2 := at(0, -t.Space(2))
				half.MoveTo(x0, y0).LineTo(x1, y1).LineTo(x2, y2).Close()
				p.FillPath(&half, ink)
			}
			blade(rad*0.62, s.Palette.Danger)
			blade(-rad*0.62, s.Palette.TextMuted.Alpha(0.6))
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
				ui.Box().Style(s.Position(s.Absolute), s.Left(size*xy[0]-w/2), s.Top(size*xy[1]-w/2), s.Align(s.Center), s.Justify(s.Center)).Style(s.Width(w), s.Height(w)).Children(func() {
					ui.Text(o.Points[i*2]).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true), s.SingleLine(true))
				})
			}
		})
		ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
			// Both readings follow the heading: the digits roll, the letter swaps.
			kit.Numeric(func() string {
				return fmt.Sprintf(o.Degrees, int(math.Round(norm(read())))%360)
			}).Style(s.FontSize(t.Rem(1.3)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true))
			ui.Text(func() string { return o.Points[int(math.Round(norm(read())/45))%8] }).
				Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger), s.NoShrink(true), s.MaxWidth(t.Space(16)), s.SingleLine(true)).
				ContentTransition(ui.ContentTransition{})
		})
	})
}

// norm folds a heading into [0, 360) so the readout and the points agree.
func norm(h float64) float64 {
	return math.Mod(math.Mod(h, 360)+360, 360)
}

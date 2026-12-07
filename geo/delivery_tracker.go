package geo

import (
	"fmt"
	"math"
	"strings"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeliveryTrackerOptions word the courier line; ETA formats minutes.
type DeliveryTrackerOptions struct {
	Courier, Role, ETA, Arrived string
	Photo                       *ui.Bitmap
	Minutes                     int
}

// DeliveryTracker moves a courier along a route by progress.
func DeliveryTracker(route []Point, progress float64, o DeliveryTrackerOptions) ui.Element {
	c := ui.Current()
	def(&o.Role, "Your courier")
	def(&o.ETA, "Arriving in %d min")
	def(&o.Arrived, "Delivered")
	if len(route) < 2 || strings.TrimSpace(o.Courier) == "" || !(progress >= 0 && progress <= 1) || o.Minutes < 0 {
		panic(fmt.Sprintf("geo: DeliveryTracker %q needs a courier, two route points, progress 0 to 1 and minutes >= 0", o.Courier))
	}
	for _, q := range route {
		valid("DeliveryTracker", o.Courier, q)
	}
	t := c.Theme()
	root := card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup)
	return root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("map")
		// TODO(mygo 1.0): .Height(t.Space(44)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		m := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(44)))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		done := m.AnimateTo("done", float32(progress), ui.Smooth)
		m.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			center, zoom := fit(route, r)
			terrain(p, r, t, center, zoom)
			xs, ys := make([]float32, len(route)), make([]float32, len(route))
			var line ui.Path
			total := float32(0)
			for i, q := range route {
				xs[i], ys[i] = project(center, q, zoom, r)
				if i == 0 {
					line.MoveTo(xs[i], ys[i])
				} else {
					line.LineTo(xs[i], ys[i])
					total += float32(math.Hypot(float64(xs[i]-xs[i-1]), float64(ys[i]-ys[i-1])))
				}
			}
			p.StrokePath(&line, t.Space(1.5), s.Palette.Text.Alpha(0.22))
			p.StrokePath(line.Trim(0, done), t.Space(1.5), s.Palette.Accent)
			// The courier sits done of the way along.
			x, y, left := xs[0], ys[0], done*total
			for i := 1; i < len(route); i++ {
				seg := float32(math.Hypot(float64(xs[i]-xs[i-1]), float64(ys[i]-ys[i-1])))
				if left <= seg || i == len(route)-1 {
					f := min(1, left/max(seg, 1e-6))
					x, y = xs[i-1]+(xs[i]-xs[i-1])*f, ys[i-1]+(ys[i]-ys[i-1])*f
					break
				}
				left -= seg
			}
			var start ui.Path
			p.FillPath(start.Circle(xs[0], ys[0], t.Space(1.25)), s.Palette.Success)
			pin(p, xs[len(xs)-1], ys[len(ys)-1], t.Space(4), s.Palette.Danger, s.Palette.Background)
			var halo, dot ui.Path
			p.FillPath(halo.Circle(x, y, t.Space(4)), s.Palette.Accent.Alpha(0.2))
			p.FillPath(dot.Circle(x, y, t.Space(2.25)), s.Palette.Background)
			var core ui.Path
			p.FillPath(core.Circle(x, y, t.Space(1.6)), s.Palette.Accent)
		}))
		c.Key("courier")
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3), t.Space(4))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
				display.Avatar(o.Courier, o.Photo).Size(t.Space(10), t.Space(10)).Style(s.NoShrink(true))
				// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Courier).Style(s.FontSize(t.Rem(0.86)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Role).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				})
				eta, ink := fmt.Sprintf(o.ETA, o.Minutes), s.Palette.Accent
				if progress == 1 {
					eta, ink = o.Arrived, s.Palette.Success
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(eta).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
			})
			// TODO(mygo 1.0): .Height(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1.25)), s.Radius(999), s.Background(s.Palette.SurfaceHover))
			bar.Draw(func(p *ui.Painter, r ui.Rect) {
				if done > 0 {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * done, H: r.H}, t.Accent.Mix(t.Success, unit(progress == 1)), r.H/2)
				}
			})
		})
	})
}

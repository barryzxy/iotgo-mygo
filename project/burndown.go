package project

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BurndownPoint is one remaining and ideal pair.
type BurndownPoint struct {
	Day       string
	Remaining float64
	Ideal     float64
}

// BurndownOptions word the chart; Left takes the remaining points.
type BurndownOptions struct{ Title, Left, Actual, Ideal string }

// Burndown shows remaining against the ideal line.
func Burndown(points []BurndownPoint, o BurndownOptions) ui.Element {
	c := ui.Current()
	if len(points) < 2 {
		panic("project: Burndown needs points")
	}
	def(&o.Title, "Burndown")
	def(&o.Left, "%s pts left")
	def(&o.Actual, "Remaining")
	def(&o.Ideal, "Ideal")
	maxValue := 0.0
	for _, point := range points {
		if point.Day == "" || point.Remaining < 0 || point.Ideal < 0 || !finite(point.Remaining) || !finite(point.Ideal) {
			panic(fmt.Sprintf("project: Burndown %q has an invalid point %q", o.Title, point.Day))
		}
		maxValue = max(maxValue, point.Remaining, point.Ideal)
	}
	if maxValue == 0 {
		maxValue = 1
	}
	t := c.Theme()
	last := points[len(points)-1]
	behind := last.Remaining > last.Ideal
	ink := s.Palette.Accent
	if behind {
		ink = s.Palette.Warning
	}
	root := card()
	root.Children(func() {
		kit.CardHead("trending-down", o.Title, func() {
			kit.Chip(fmt.Sprintf(o.Left, strconv.FormatFloat(last.Remaining, 'f', -1, 64)), ink)
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Height(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			chart := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(36)))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			draw := chart.Keyframes("draw", []ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				for i := range 5 {
					y := r.Y + r.H*float32(i)/4
					p.Line(r.X, y, r.X+r.W, y, 1, s.Palette.Border.Alpha(0.6))
				}
				at := func(i int, v float64) (float32, float32) {
					return r.X + r.W*(float32(i)+0.5)/float32(len(points)), r.Y + r.H*(1-float32(v/maxValue))
				}
				var actual, ideal, area ui.Path
				for i, point := range points {
					xa, ya := at(i, point.Remaining)
					_, yi := at(i, point.Ideal)
					if i == 0 {
						actual.MoveTo(xa, ya)
						ideal.MoveTo(xa, yi)
						area.MoveTo(xa, r.Y+r.H).LineTo(xa, ya)
					} else {
						actual.LineTo(xa, ya)
						ideal.LineTo(xa, yi)
						area.LineTo(xa, ya)
					}
				}
				end, _ := at(len(points)-1, 0)
				area.LineTo(end, r.Y+r.H).Close()
				p.StrokePath(&ideal, 1.5, s.Palette.TextMuted.Alpha(0.45))
				p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * draw, H: r.H}, 0, func() { p.FillPath(&area, ink.Alpha(0.12)) })
				p.StrokePath(actual.Trim(0, draw), 2, ink)
				for i, point := range points {
					x, y := at(i, point.Remaining)
					if x > r.X+r.W*draw+1 {
						break
					}
					ring, dot := t.Space(0.75), t.Space(0.5)
					p.Fill(ui.Rect{X: x - ring, Y: y - ring, W: 2 * ring, H: 2 * ring}, s.Palette.Background, ring)
					p.Fill(ui.Rect{X: x - dot, Y: y - dot, W: 2 * dot, H: 2 * dot}, ink, dot)
				}
			}))
			// Labels own spans around their points and truncate inside.
			stride, last := (len(points)+5)/6, len(points)-1
			var shown []int
			for i := range points {
				if i == 0 || i == last || (i%stride == 0 && i <= last-stride) {
					shown = append(shown, i)
				}
			}
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				at := 0.0
				for k, i := range shown {
					mid := float64(i) + 0.5
					from, to, justify := 0.0, float64(len(points)), s.Center
					switch {
					case len(shown) == 1:
					case k == 0:
						to, justify = (mid+float64(shown[1])+0.5)/2, s.Start
					case k == len(shown)-1:
						from, justify = (mid+float64(shown[k-1])+0.5)/2, s.End
					default:
						half := float64(min(i-shown[k-1], shown[k+1]-i)) / 2
						from, to = mid-half, mid+half
					}
					if from > at {
						ui.Box().Style(s.Grow(float32(from-at)), s.Basis(0))
					}
					// TODO(mygo 1.0): .Grow(float32(to - from)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Grow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Grow(float32(to-from)), s.Basis(0), s.MinWidth(0), s.Justify(justify)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(points[i].Day).Style(s.FontSize(t.Rem(0.6)), s.MinWidth(0), s.SingleLine(true))
					})
					at = to
				}
			})
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(3))).Children(func() {
				legend(o.Actual, ink)
				legend(o.Ideal, s.Palette.TextMuted.Alpha(0.45))
			})
		})
	})
	return root
}

// legend is a colored swatch and its name.
func legend(name string, ink s.Color) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Width(t.Space(3)), s.Height(t.Space(1))).Style(s.Radius(999), s.Background(ink))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(name).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
	})
}

package geo

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ElevationOptions word the profile; High, Low and At format values.
type ElevationOptions struct {
	Title, High, Low, At string
	Imperial             bool
	Units                Units
}

// Elevation is a route's height profile; hover reads a point.
func Elevation(samples []float64, length float64, o ElevationOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Elevation")
	def(&o.High, "High %s")
	def(&o.Low, "Low %s")
	def(&o.At, "%s at %s")
	o.Units.fill()
	if len(samples) < 2 || len(samples) > 200 {
		panic(fmt.Sprintf("geo: Elevation %q needs 2 to 200 samples, got %d", o.Title, len(samples)))
	}
	meters("Elevation", o.Title, length)
	lo, hi, gain, loss := samples[0], samples[0], 0.0, 0.0
	for i, h := range samples {
		if !(h >= -500 && h <= 9000) {
			panic(fmt.Sprintf("geo: Elevation %q needs heights from -500 to 9,000 m, got %v", o.Title, h))
		}
		lo, hi = min(lo, h), max(hi, h)
		if i > 0 {
			if d := h - samples[i-1]; d > 0 {
				gain += d
			} else {
				loss -= d
			}
		}
	}
	height := func(m float64) string {
		if o.Imperial {
			return fmt.Sprintf(o.Units.Feet, strconv.FormatFloat(math.Round(m*3.28084), 'f', 0, 64))
		}
		return fmt.Sprintf(o.Units.Meters, strconv.FormatFloat(math.Round(m), 'f', 0, 64))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			tile("mountain", s.Palette.Success, t.Space(9))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Children(func() {
			for i, v := range [2]float64{gain, loss} {
				mark, ink, sign := "trending-up", s.Palette.Success, "+"
				if i == 1 {
					mark, ink, sign = "trending-down", s.Palette.Danger, "−"
				}
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(ink.Alpha(0.12))).Children(func() {
					glyph(mark, 12).Style(s.TextColor(ink))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(56)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(sign+height(v)).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true), s.MaxWidth(t.Space(56)), s.SingleLine(true))
				})
			}
		})
		span0 := max(hi-lo, 1)
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("chart")
		// TODO(mygo 1.0): .Height(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		chart := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(36)), s.Align(s.Stretch))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		grow := chart.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		hover := -1
		chart.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			n := len(samples)
			at := func(i int) (float32, float32) {
				x := r.X + r.W*float32(i)/float32(n-1)
				y := r.Y + r.H - r.H*0.85*float32((samples[i]-lo)/span0)*grow - r.H*0.08
				return x, y
			}
			var area, line ui.Path
			area.MoveTo(r.X, r.Y+r.H)
			for i := range n {
				x, y := at(i)
				area.LineTo(x, y)
				if i == 0 {
					line.MoveTo(x, y)
				} else {
					line.LineTo(x, y)
				}
			}
			area.LineTo(r.X+r.W, r.Y+r.H).Close()
			p.FillPath(&area, s.Palette.Success.Alpha(0.16))
			p.StrokePath(&line, t.Space(0.5), s.Palette.Success)
			if hover >= 0 {
				x, y := at(hover)
				p.Fill(ui.Rect{X: x - 0.5, Y: r.Y, W: 1, H: r.H}, s.Palette.Text.Alpha(0.35), 0)
				var dot ui.Path
				p.FillPath(dot.Circle(x, y, t.Space(1.25)), s.Palette.Success)
			}
		}))
		chart.Children(func() {
			for i := range samples {
				c.Key(i)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill)).Hovered() {
					hover = i
				}
			}
		})
		c.Key("readout")
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			if i := hover; i >= 0 {
				where := span(length*float64(i)/float64(len(samples)-1), o.Imperial, o.Units)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.At, height(samples[i]), where)).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				return
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(56)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(fmt.Sprintf(o.High, height(hi))).Style(s.FontSize(t.Rem(0.76)), s.NoShrink(true), s.MaxWidth(t.Space(56)), s.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(56)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(fmt.Sprintf(o.Low, height(lo))).Style(s.FontSize(t.Rem(0.76)), s.NoShrink(true), s.MaxWidth(t.Space(56)), s.SingleLine(true))
			ui.Box().Style(s.Grow(1))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(56)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(span(length, o.Imperial, o.Units)).Style(s.FontSize(t.Rem(0.76)), s.NoShrink(true), s.MaxWidth(t.Space(56)), s.SingleLine(true))
		})
	})
}

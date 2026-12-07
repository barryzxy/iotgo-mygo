package dashboard

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnomalyOptions word the card; Flagged takes the count.
type AnomalyOptions struct{ Title, Flagged string }

// Anomaly charts a series with flagged points pulsing and listed.
func Anomaly(points []Point, flags []int, o AnomalyOptions) ui.Element {
	c := ui.Current()
	if len(points) < 2 || len(flags) == 0 {
		panic("dashboard: Anomaly needs two points and a flag")
	}
	for i, index := range flags {
		if index < 0 || index >= len(points) || slices.Index(flags, index) != i {
			panic(fmt.Sprintf("dashboard: Anomaly flag %d must be a unique point index", index))
		}
	}
	lo, hi := points[0].Value, points[0].Value
	for _, point := range points {
		if !finite(point.Value) {
			panic(fmt.Sprintf("dashboard: Anomaly value at %q must be finite", point.Label))
		}
		lo, hi = min(lo, point.Value), max(hi, point.Value)
	}
	span := hi - lo
	if !finite(span) {
		panic("dashboard: Anomaly range overflows")
	}
	def(&o.Title, "Anomalies")
	def(&o.Flagged, "%d flagged")
	t := c.Theme()
	root := card()
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
	phase := root.Loop("pulse", 1400*time.Millisecond, ui.Linear)
	root.Children(func() {
		kit.CardHead("radar", o.Title, func() { kit.Chip(fmt.Sprintf(o.Flagged, len(flags)), s.Palette.Danger) })
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			// TODO(mygo 1.0): .Height(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			chart := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(28)))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			draw := chart.Keyframes("crychic.draw", []ui.Keyframe{{Value: 0}, {At: 800 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				pad := t.Space(3)
				at := func(i int) (float32, float32) {
					x := r.X + pad + (r.W-2*pad)*float32(i)/float32(len(points)-1)
					y := r.Y + r.H/2
					if span > 0 {
						y = r.Y + pad + (r.H-2*pad)*(1-float32((points[i].Value-lo)/span))
					}
					return x, y
				}
				var line, area ui.Path
				x0, _ := at(0)
				xn, _ := at(len(points) - 1)
				area.MoveTo(x0, r.Y+r.H)
				for i := range points {
					x, y := at(i)
					if i == 0 {
						line.MoveTo(x, y)
					} else {
						line.LineTo(x, y)
					}
					area.LineTo(x, y)
				}
				area.LineTo(xn, r.Y+r.H).Close()
				p.FillPath(&area, s.Palette.Accent.Alpha(0.1*draw))
				p.StrokePath(line.Trim(0, draw), t.Space(0.5), s.Palette.Accent)
				for _, index := range flags {
					x, y := at(index)
					halo := t.Space(1.5) + t.Space(2)*phase
					p.Fill(ui.Rect{X: x - halo, Y: y - halo, W: 2 * halo, H: 2 * halo}, s.Palette.Danger.Alpha(0.3*(1-phase)*draw), 999)
					d := t.Space(2.5)
					p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, s.Palette.Danger.Alpha(draw), 999)
				}
			}))
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)))
			list.Children(func() {
				for i, index := range flags {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(index)
					point := points[index]
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(s.Palette.Danger.Alpha(0.06)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius), s.Background(s.Palette.
						Danger.Alpha(0.06)))
					kit.Stagger(list, row, i).Children(func() {
						ui.Icon(icon.Must("triangle-alert")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.Danger))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(point.Label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(number(point.Value)).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
					})
				}
			})
		})
	})
	return root
}

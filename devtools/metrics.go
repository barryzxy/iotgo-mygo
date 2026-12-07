package devtools

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Metric is one named series; Lower marks lower as better.
type Metric struct {
	Name, Unit string
	Points     []float64
	Lower      bool
}

// MetricsOptions format the change; Change takes a signed percent.
type MetricsOptions struct{ Change string }

// Metrics shows metric charts in a grid.
func Metrics(metrics []Metric, o MetricsOptions) ui.Element {
	c := ui.Current()
	if len(metrics) == 0 {
		panic("devtools: Metrics needs metrics")
	}
	names := make([]string, len(metrics))
	for i, m := range metrics {
		if len(m.Points) < 2 {
			panic(fmt.Sprintf("devtools: Metrics %q needs at least two points", m.Name))
		}
		bounds("Metrics "+m.Name, m.Points)
		if first := m.Points[0]; first != 0 && !finite((m.Points[len(m.Points)-1]-first)/math.Abs(first)*100) {
			panic(fmt.Sprintf("devtools: Metrics %q change overflows", m.Name))
		}
		names[i] = m.Name
	}
	unique("Metrics", names)
	def(&o.Change, "%+.4g%%")
	t := c.Theme()
	inks := []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2.5))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, m := range metrics {
			ink := inks[i%len(inks)]
			lo, hi := bounds("Metrics "+m.Name, m.Points)
			first, last := m.Points[0], m.Points[len(m.Points)-1]
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(m.Name)
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			tileBox := ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(1.5)), s.Padding(t.Space(3)), s.Radius(t.Radius*1.5), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Background(s.Palette.
				Background))
			kit.Stagger(root, tileBox, i).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(m.Name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5)), s.Align(s.End)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(1.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(strconv.FormatFloat(last, 'g', 4, 64)).Style(s.FontSize(t.Rem(1.3)), s.FontWeight(s.Bold), s.NoShrink(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(m.Unit).Style(s.FontSize(t.Rem(0.75)), s.Padding(0, 0, t.Space(0.5), 0), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					if first != 0 {
						pct := (last - first) / math.Abs(first) * 100
						good, bad := s.Palette.Success, s.Palette.Danger
						if m.Lower {
							good, bad = bad, good
						}
						tone := s.Palette.TextMuted
						if pct > 0 {
							tone = good
						} else if pct < 0 {
							tone = bad
						}
						kit.Chip(fmt.Sprintf(o.Change, pct), tone)
					}
				})
				// TODO(mygo 1.0): .Height(t.Space(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				chart := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(12)))
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
				draw := chart.Keyframes("draw", []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
				chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
					line := spark(r, m.Points, lo, hi)
					area := spark(r, m.Points, lo, hi)
					area.LineTo(r.X+r.W, r.Y+r.H)
					area.LineTo(r.X, r.Y+r.H)
					p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * draw, H: r.H}, 0, func() {
						p.FillPath(area.Close(), ink.Alpha(0.12))
					})
					p.StrokePath(line.Trim(0, draw), t.Space(0.5), ink)
				}))
			})
		}
	})
	return root
}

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

// MemoryOptions word the card; Value, Peak and Limit are formats.
type MemoryOptions struct{ Title, Value, Peak, Limit string }

// Memory charts heap use over time against a limit.
func Memory(samples []float64, limit float64, o MemoryOptions) ui.Element {
	c := ui.Current()
	lo, hi := bounds("Memory", samples)
	if lo < 0 || !finite(limit) || limit <= 0 || len(samples) < 2 {
		panic(fmt.Sprintf("devtools: Memory %q needs two or more non-negative samples and a positive limit", o.Title))
	}
	def(&o.Title, "Heap")
	def(&o.Value, "%s MB")
	def(&o.Peak, "Peak %s")
	def(&o.Limit, "Limit %s")
	t := c.Theme()
	now := samples[len(samples)-1]
	ink := s.Palette.Accent
	switch {
	case now >= limit*0.9:
		ink = s.Palette.Danger
	case now >= limit*0.7:
		ink = s.Palette.Warning
	}
	// Scale by the peak first so headroom cannot overflow.
	peak := max(hi, limit)
	scaled := make([]float64, len(samples))
	for i, v := range samples {
		scaled[i] = v / peak
	}
	num := func(v float64) string { return fmt.Sprintf(o.Value, strconv.FormatFloat(math.Round(v), 'g', 6, 64)) }
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile("memory-stick", ink, t.Space(9))
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold))
				// TODO(mygo 1.0): .FontSize(t.Rem(1.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(num(now)).Style(s.FontSize(t.Rem(1.3)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
				kit.Chip(fmt.Sprintf(o.Peak, num(hi)), s.Palette.Warning)
				kit.Chip(fmt.Sprintf(o.Limit, num(limit)), s.Palette.Danger)
			})
		})
		// TODO(mygo 1.0): .Height(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		chart := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(28)))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		draw := chart.Keyframes("draw", []ui.Keyframe{{Value: 0}, {At: 800 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		col := ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy).Get()
		chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			ly := r.Y + r.H - r.H*float32(limit/peak/1.1)
			for x := r.X; x < r.X+r.W; x += t.Space(3) {
				p.Line(x, ly, min(x+t.Space(1.5), r.X+r.W), ly, 1, s.Palette.Danger.Alpha(0.6))
			}
			area := spark(r, scaled, 0, 1.1)
			area.LineTo(r.X+r.W, r.Y+r.H)
			area.LineTo(r.X, r.Y+r.H)
			p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * draw, H: r.H}, 0, func() { p.FillPath(area.Close(), col.Alpha(0.15)) })
			p.StrokePath(spark(r, scaled, 0, 1.1).Trim(0, draw), t.Space(0.5), col)
		}))
	})
	return root
}

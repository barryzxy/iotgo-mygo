package home

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EnergyOptions word the chart; Labels name each bar.
type EnergyOptions struct {
	Title, Unit, Peak string
	Labels            []string
}

// Energy charts energy use per period; hover reads a bar.
func Energy(use []float64, o EnergyOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Energy today")
	def(&o.Unit, "kWh")
	def(&o.Peak, "Peak %s")
	if len(use) < 2 || len(use) > 48 || len(o.Labels) != len(use) {
		panic(fmt.Sprintf("home: Energy %q needs 2 to 48 values, each with a label", o.Title))
	}
	unique("Energy", o.Labels)
	peak, total := 0, 0.0
	for i, v := range use {
		if !(v >= 0 && v <= 1e6) {
			panic(fmt.Sprintf("home: Energy %q value %q must be 0 to 1e6", o.Title, o.Labels[i]))
		}
		if v > use[peak] {
			peak = i
		}
		total += v
	}
	top := math.Max(use[peak], 1e-9)
	t := c.Theme()
	kwh := func(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("zap", o.Title, func() {
			// A bounded chip: long labels truncate, the title keeps room.
			// TODO(mygo 1.0): .MaxWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(s.Palette.Warning.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.MinWidth(0), s.MaxWidth(t.Space(40)), s.Padding(t.Space(0.25), t.Space(2)), s.Radius(999), s.Background(s.Palette.Warning.Alpha(0.12))).
				Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf(o.Peak, o.Labels[peak]).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Warning), s.MinWidth(0), s.SingleLine(true))
				})
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(3))).Children(func() {
			hover := -1
			// TODO(mygo 1.0): .Height(t.Space(26)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			chart := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(26)), s.Gap(t.Space(0.75)), s.Align(s.Stretch))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			grow := chart.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			chart.Children(func() {
				for i, v := range use {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					col := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill))
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					on := col.Hovered()
					if on {
						hover = i
					}
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					h := col.AnimateTo("h", float32(v/top), ui.Smooth)
					base := s.Palette.Accent
					if i == peak {
						base = s.Palette.Warning
					}
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					ink := col.AnimateColor("ink", base.Alpha(0.5+0.5*unit(on)), ui.Snappy)
					col.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						bh := max(t.Space(0.5), r.H*h*grow)
						p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - bh, W: r.W, H: bh}, ink, t.Space(0.5))
					}))
				}
			})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
				for i, at := range [3]int{0, len(use) / 2, len(use) - 1} {
					align := [3]s.Alignment{s.Start, s.Center, s.End}[i]
					// TODO(mygo 1.0): .FontSize(t.Rem(0.62)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextAlign(align) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextAlign(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Labels[at]).Style(s.FontSize(t.Rem(0.62)), s.Grow(1), s.Basis(0), s.MinWidth(0), s.TextAlign(align), s.SingleLine(true))
				}
			})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.End), s.Padding(t.Space(2), 0, 0, 0)).Children(func() {
				value, note := total, o.Title
				if hover >= 0 {
					value, note = use[hover], o.Labels[hover]
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(1.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(kwh(value)).Style(s.FontSize(t.Rem(1.4)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Unit).Style(s.FontSize(t.Rem(0.74)), s.NoShrink(true))
				ui.Spacer()
				// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(note).Style(s.FontSize(t.Rem(0.74)), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})
		})
	})
	return root
}

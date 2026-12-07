package health

import (
	"fmt"
	"math"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WeightPoint is a labelled weigh-in.
type WeightPoint struct {
	Label string
	Value float64
}

// WeightOptions word the card; Goal 0 draws no goal line.
type WeightOptions struct {
	Title, Unit, Change, Target string
	Goal                        float64
}

// Weight draws a weight trend with its change and goal.
func Weight(points []WeightPoint, o WeightOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Weight")
	if len(points) < 2 || len(points) > 120 || !(o.Goal == 0 || o.Goal > 0 && o.Goal < 1000) {
		panic(fmt.Sprintf("health: Weight %q needs 2 to 120 points and a goal of 0 to 1000", o.Title))
	}
	values := make([]float64, len(points))
	lo, hi := math.Inf(1), math.Inf(-1)
	for i, p := range points {
		if strings.TrimSpace(p.Label) == "" || !(p.Value > 0 && p.Value < 1000) {
			panic(fmt.Sprintf("health: Weight %q point %d needs a label and a value of 0 to 1000", o.Title, i))
		}
		values[i] = p.Value
		lo, hi = min(lo, p.Value), max(hi, p.Value)
	}
	if o.Goal > 0 {
		lo, hi = min(lo, o.Goal), max(hi, o.Goal)
	}
	pad := max(0.5, (hi-lo)*0.15)
	def(&o.Unit, "kg")
	def(&o.Change, "%+.1f %s")
	def(&o.Target, "Goal %.1f %s")
	t := c.Theme()
	first, last := values[0], values[len(values)-1]
	delta := math.Round((last-first)*10) / 10
	ink := s.Palette.TextMuted
	if o.Goal > 0 && delta != 0 {
		ink = s.Palette.Warning
		if math.Abs(last-o.Goal) < math.Abs(first-o.Goal) {
			ink = s.Palette.Success
		}
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(tile("scale", s.Palette.Accent, t.Space(11)), s.Transform{Scale: 0.6}, 0)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.End)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(1.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprintf("%.1f", last)).Style(s.FontSize(t.Rem(1.6)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Unit).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true))
				})
			})
			kit.Chip(fmt.Sprintf(o.Change, delta, o.Unit), ink)
		})
		guide := math.NaN()
		if o.Goal > 0 {
			guide = o.Goal
		}
		trend(values, lo-pad, hi+pad, s.Palette.Accent, t.Space(24), guide)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(points[0].Label).Style(s.FontSize(t.Rem(0.66)), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true))
			ui.Box().Style(s.Grow(1))
			if o.Goal > 0 {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(o.Target, o.Goal, o.Unit)).Style(s.FontSize(t.Rem(0.66)), s.FontWeight(s.Bold), s.NoShrink(true), s.SingleLine(true))
				ui.Box().Style(s.Grow(1))
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(points[len(points)-1].Label).Style(s.FontSize(t.Rem(0.66)), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true))
		})
	})
	return root
}

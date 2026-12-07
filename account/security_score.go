package account

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SecurityStep is one account security recommendation.
type SecurityStep struct {
	Title string
	Done  bool
}

// SecurityScoreOptions word the card; Done takes done and total.
type SecurityScoreOptions struct{ Label, Out, Strong, Fair, Weak, Done string }

// SecurityScore shows a score ring with steps.
func SecurityScore(score int, steps []SecurityStep, o SecurityScoreOptions) ui.Element {
	c := ui.Current()
	if score < 0 || score > 100 || len(steps) == 0 {
		panic(fmt.Sprintf("account: SecurityScore %q needs a 0-100 score and steps", o.Label))
	}
	def(&o.Label, "Security score")
	def(&o.Out, "/ 100")
	def(&o.Strong, "Strong")
	def(&o.Fair, "Fair")
	def(&o.Weak, "At risk")
	def(&o.Done, "%d of %d done")
	t := c.Theme()
	band, ink := o.Weak, style.Palette.Danger
	switch {
	case score >= 80:
		band, ink = o.Strong, style.Palette.Success
	case score >= 50:
		band, ink = o.Fair, style.Palette.Warning
	}
	done := 0
	for _, s := range steps {
		if s.Title == "" {
			panic(fmt.Sprintf("account: SecurityScore %q step needs a title", o.Label))
		}
		if s.Done {
			done++
		}
	}
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(4)), style.Align(style.Center), style.Padding(t.Space(4))).Children(func() {
			dial := ui.Box().Size(t.Space(22), t.Space(22)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			grow := dial.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 800 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			fill := grow * dial.AnimateTo("score", float32(score)/100, ui.Smooth)
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			col := dial.AnimateColor("ink", ink, ui.Snappy)
			dial.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-t.Space(1)
				p.StrokePath(arc(cx, cy, rad, 1), t.Space(1.75), style.Palette.SurfaceHover)
				if fill > 0 {
					p.StrokePath(arc(cx, cy, rad, fill), t.Space(1.75), col)
				}
			}))
			dial.Children(func() {
				ui.Column().Style(style.Align(style.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprint(score)).Style(style.FontSize(t.Rem(1.5)), style.FontWeight(style.Bold), style.NoShrink(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Out).Style(style.FontSize(t.Rem(0.7)), style.NoShrink(true))
				})
			})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(1))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Label).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.Width(style.Fill))
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(band)
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(band, ink).Style(style.AlignSelf(style.Start)), style.Transform{Scale: 0.7}, 0)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(o.Done, done, len(steps))).Style(style.FontSize(t.Rem(0.78)))
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(0.5)), style.Padding(0, t.Space(2), t.Space(2), t.Space(2)), style.BorderColor(style.Palette.
			Border), style.BorderWidth(1, 0, 0, 0))
		list.Children(func() {
			for i, step := range steps {
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center), style.Padding(t.Space(2)), style.Radius(t.Radius))
				kit.Stagger(list, row, i).Children(func() {
					c.Key(step.Done)
					mark, tint := "circle", style.Palette.TextMuted
					if step.Done {
						mark, tint = "circle-check", style.Palette.Success
					}
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(glyph(mark, 18).Style(style.TextColor(tint)), style.Transform{Scale: 0.5}, 0)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					title := ui.Text(step.Title).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0))
					if step.Done {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						title.TextColor(style.Palette.TextMuted)
					}
				})
			}
		})
	})
	return root
}

// arc runs clockwise from the top for share.
func arc(cx, cy, r, share float32) *ui.Path {
	var p ui.Path
	n := 64
	for i := 0; i <= n; i++ {
		a := float64(share)*2*math.Pi*float64(i)/float64(n) - math.Pi/2
		x, y := cx+r*float32(math.Cos(a)), cy+r*float32(math.Sin(a))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return &p
}

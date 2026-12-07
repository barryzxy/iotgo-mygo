package finance

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CreditScoreOptions word the gauge; Note sits under the band.
type CreditScoreOptions struct{ Title, Note, Poor, Fair, Good, Excellent string }

// CreditScore shows a score on a banded, sweeping arc.
func CreditScore(score int, o CreditScoreOptions) ui.Element {
	c := ui.Current()
	if score < 300 || score > 850 {
		panic(fmt.Sprintf("finance: CreditScore %d must be 300–850", score))
	}
	def(&o.Title, "Credit score")
	def(&o.Poor, "Poor")
	def(&o.Fair, "Fair")
	def(&o.Good, "Good")
	def(&o.Excellent, "Excellent")
	t := c.Theme()
	bands := []struct {
		from int
		ink  s.Color
		name string
	}{{300, s.Palette.Danger, o.Poor}, {550, s.Palette.Warning, o.Fair}, {650, s.Palette.Accent, o.Good}, {750, s.Palette.Success, o.Excellent}}
	band := bands[0]
	for _, b := range bands {
		if score >= b.from {
			band = b
		}
	}
	at := func(v int) float32 { return float32(v-300) / 550 }
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("gauge", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(1)), s.Padding(t.Space(4), t.Space(3), t.Space(3), t.Space(3))).Children(func() {
			arc := ui.Box().Style(s.Width(t.Space(56)), s.Height(t.Space(30)))
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			sweep := arc.AnimateTo("score", at(score), ui.Smooth)
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			ink := arc.AnimateColor("ink", band.ink, ui.Snappy)
			arc.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				stroke := t.Space(3)
				cx, cy := r.X+r.W/2, r.Y+r.H-stroke/2
				rad := min(r.W/2, r.H) - stroke
				var ring ui.Path
				ring.Circle(cx, cy, rad)
				for i, b := range bands {
					end := 850
					if i+1 < len(bands) {
						end = bands[i+1].from
					}
					p.StrokePath(ring.Trim(0.5+0.5*at(b.from)+0.004, 0.5+0.5*at(end)-0.004), stroke, b.ink.Alpha(0.18))
				}
				p.StrokePath(ring.Trim(0.5, 0.5+0.5*sweep), stroke, ink)
				angle := math.Pi * float64(1+sweep)
				x, y := cx+rad*float32(math.Cos(angle)), cy+rad*float32(math.Sin(angle))
				d := stroke + t.Space(1.5)
				p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, s.Palette.Background, 999)
				p.Fill(ui.Rect{X: x - stroke/2, Y: y - stroke/2, W: stroke, H: stroke}, ink, 999)
			}))
			arc.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.End), s.Gap(t.Space(0.5))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(2.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprint(score)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(2.2)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
					kit.Chip(band.name, band.ink)
				})
			})
			// TODO(mygo 1.0): .Width(t.Space(56)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(t.Space(56))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted("300").Style(s.FontSize(t.Rem(0.7)), s.Grow(1))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted("850").Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
			})
			if o.Note != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
			}
		})
	})
	return root
}

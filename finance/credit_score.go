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
	t := ui.Untrack(c.Theme)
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
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("gauge", o.Title, nil)
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(1)), s.Padding(t.Space(4), t.Space(3), t.Space(3), t.Space(3))).Children(func() {
			arc := ui.Box().Style(s.Width(t.Space(56)), s.Height(t.Space(30)))
			// 指针扫到分数是一次性入场：目标就是分数，值从 0 补间过去。
			sweep := ui.AnimateTo(func() float32 { return at(score) }, ui.Smooth)
			arc.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				pos := sweep.Get()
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
				p.StrokePath(ring.Trim(0.5, 0.5+0.5*pos), stroke, band.ink)
				angle := math.Pi * float64(1+pos)
				x, y := cx+rad*float32(math.Cos(angle)), cy+rad*float32(math.Sin(angle))
				d := stroke + t.Space(1.5)
				p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, s.Palette.Background, 999)
				p.Fill(ui.Rect{X: x - stroke/2, Y: y - stroke/2, W: stroke, H: stroke}, band.ink, 999)
			}))
			arc.Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.End), s.Gap(t.Space(0.5))).Children(func() {
					kit.Numeric(fmt.Sprint(score)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(2.2)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
					kit.Chip(band.name, band.ink)
				})
			})
			ui.Row().Style(s.Width(t.Space(56))).Children(func() {
				kit.Muted("300").Style(s.FontSize(t.Rem(0.7)), s.Grow(1))
				kit.Muted("850").Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
			})
			if o.Note != "" {
				kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
			}
		})
	})
	return root
}

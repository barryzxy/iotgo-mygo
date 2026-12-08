package dashboard

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NPSWidgetOptions word the card; Score takes the NPS.
type NPSWidgetOptions struct{ Title, Score, Promoters, Passives, Detractors string }

// NPSWidget shows the score on a scale over three groups.
func NPSWidget(promoters, passives, detractors int, o NPSWidgetOptions) ui.Element {
	c := ui.Current()
	if promoters < 0 || passives < 0 || detractors < 0 {
		panic("dashboard: NPSWidget needs counts of zero or more")
	}
	total := float64(promoters) + float64(passives) + float64(detractors)
	if total == 0 {
		panic("dashboard: NPSWidget needs one response")
	}
	def(&o.Title, "Net Promoter Score")
	def(&o.Score, "NPS %d")
	def(&o.Promoters, "Promoters")
	def(&o.Passives, "Passives")
	def(&o.Detractors, "Detractors")
	score := int(math.Round(100 * (float64(promoters) - float64(detractors)) / total))
	t := ui.Untrack(c.Theme)
	ink := s.Palette.Danger
	switch {
	case score >= 50:
		ink = s.Palette.Success
	case score >= 0:
		ink = s.Palette.Warning
	}
	groups := []struct {
		name  string
		count int
		ink   s.Color
	}{{o.Promoters, promoters, s.Palette.Success}, {o.Passives, passives, s.Palette.Warning}, {o.Detractors, detractors, s.Palette.Danger}}
	root := card()
	root.Children(func() {
		kit.CardHead("smile", o.Title, nil)
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			kit.Numeric(fmt.Sprintf(o.Score, score)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.8)), s.TextColor(ink), s.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
			scale := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(4)))
			// 指针位置是补间：建一次，Draw 里取当前值才会滑过去。
			target := float32(score+100) / 200
			at := ui.AnimateTo(func() float32 { return target }, ui.Smooth)
			scale.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				y := r.Y + r.H/2
				seg := []s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.Success}
				for i, col := range seg {
					w := r.W / 3
					p.Fill(ui.Rect{X: r.X + w*float32(i) + t.Space(0.25), Y: y - t.Space(0.5), W: w - t.Space(0.5), H: t.Space(1)}, col.Alpha(0.35), 999)
				}
				x, d := r.X+t.Space(1.5)+(r.W-t.Space(3))*at.Get(), t.Space(3.5)
				p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, s.Palette.Background, 999)
				p.Fill(ui.Rect{X: x - d/3, Y: y - d/3, W: 2 * d / 3, H: 2 * d / 3}, ink, 999)
			}))
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
			list.Children(func() {
				for i, g := range groups {

					share := float64(g.count) / total
					line := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Key(i)

					kit.Stagger(list, line, i).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(g.ink))
							ui.Text(g.name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							kit.Numeric(number(g.count)).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
							kit.Numeric(fmt.Sprintf("%.0f%%", 100*share)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Width(t.Space(10)), s.TextAlign(s.End), s.NoShrink(true))
						})
						progress(share, g.ink)
					})
				}
			})
		})
	})
	return root
}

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
	t := c.Theme()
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
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(1.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Score, score)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.8)), s.TextColor(ink), s.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
			// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			scale := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(4)))
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			at := ui.AnimateTo(func() float32 { return float32(score+100) / 200 }, ui.Smooth).Get()
			scale.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				y := r.Y + r.H/2
				seg := []s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.Success}
				for i, col := range seg {
					w := r.W / 3
					p.Fill(ui.Rect{X: r.X + w*float32(i) + t.Space(0.25), Y: y - t.Space(0.5), W: w - t.Space(0.5), H: t.Space(1)}, col.Alpha(0.35), 999)
				}
				x, d := r.X+t.Space(1.5)+(r.W-t.Space(3))*at, t.Space(3.5)
				p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, s.Palette.Background, 999)
				p.Fill(ui.Rect{X: x - d/3, Y: y - d/3, W: 2 * d / 3, H: 2 * d / 3}, ink, 999)
			}))
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
			list.Children(func() {
				for i, g := range groups {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					share := float64(g.count) / total
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					line := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
					kit.Stagger(list, line, i).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .Background(g.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(g.ink))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(g.name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Numeric(number(g.count)).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Width(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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

package dashboard

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UsersOptions word the card.
type UsersOptions struct{ Title string }

// Users charts active users as bars; hover shows a day.
func Users(points []Point, o UsersOptions) ui.Element {
	c := ui.Current()
	if len(points) < 2 || len(points) > 31 {
		panic("dashboard: Users needs 2–31 points")
	}
	peak := 0.0
	for _, point := range points {
		if point.Label == "" || point.Value < 0 || !finite(point.Value) {
			panic(fmt.Sprintf("dashboard: Users point %q needs a label and a count of zero or more", point.Label))
		}
		peak = max(peak, point.Value)
	}
	if peak == 0 {
		peak = 1
	}
	def(&o.Title, "Active users")
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		kit.CardHead("users", o.Title, nil)
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			// 悬停列是共享状态：一根信号记住下标，读数行用 DynamicOn 跟着它重建。
			hot := ui.NewSignal(-1)
			chart := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(28)), s.Gap(t.Space(1)), s.Align(s.Stretch))
			grow := kit.Ramp(700*time.Millisecond, ui.EaseOut)
			chart.Children(func() {
				for i, point := range points {
					col := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill)).Key(i)
					colHot := kit.Hover(col)
					target := float32(point.Value / peak)
					h := ui.AnimateTo(func() float32 { return target }, ui.Smooth)
					ink := ui.AnimateColorTo(func() s.Color {
						return s.Palette.Accent.Alpha(0.35 + 0.65*unit(colHot.Get() || i == len(points)-1))
					}, ui.Snappy)
					col.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						bh := max(t.Space(0.5), r.H*h.Get()*grow(p))
						p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - bh, W: r.W, H: bh}, ink.Get(), t.Space(0.75))
					}))
					col.OnHover(func(in bool) {
						if in {
							hot.Set(i)
						} else if hot.Get() == i {
							hot.Set(-1)
						}
					})
				}
			})
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				kit.Muted(points[0].Label).Style(s.FontSize(t.Rem(0.7)), s.Grow(1))
				kit.Muted(points[len(points)-1].Label).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
			})
			ui.DynamicOn(hot.Get, func(idx int) {
				shown := len(points) - 1
				if idx >= 0 {
					shown = idx
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), 0, 0, 0), s.BorderColor(s.Palette.
					Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
					kit.Numeric(number(points[shown].Value)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.5)), s.NoShrink(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
					kit.Muted(points[shown].Label).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).
						ContentTransition(ui.ContentTransition{})
					if prev := points[max(shown-1, 0)].Value; shown > 0 && prev > 0 {
						change := 100 * ((points[shown].Value - prev) / prev)
						if !finite(change) {
							panic("dashboard: Users change overflows")
						}
						deltaChip(fmt.Sprintf("%+.1f%%", change))
					}
				})
			})
		})
	})
	return root
}

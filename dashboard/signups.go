package dashboard

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SignupDay is one day's signup count.
type SignupDay struct {
	Label string
	Count int
}

// SignupsOptions word the card; Total takes the sum.
type SignupsOptions struct{ Title, Total string }

// Signups charts signups by day; hover shows a count.
func Signups(days []SignupDay, o SignupsOptions) ui.Element {
	c := ui.Current()
	if len(days) == 0 || len(days) > 14 {
		panic("dashboard: Signups needs 1–14 days")
	}
	peak, total := 1, 0
	for _, day := range days {
		if day.Label == "" || day.Count < 0 || total > math.MaxInt-day.Count {
			panic(fmt.Sprintf("dashboard: Signups day %q needs a label and a count that sums", day.Label))
		}
		peak = max(peak, day.Count)
		total += day.Count
	}
	def(&o.Title, "Signups")
	def(&o.Total, "%s total")
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		kit.CardHead("user-plus", o.Title, func() { kit.Chip(fmt.Sprintf(o.Total, number(total)), s.Palette.Accent) })
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			// 悬停哪一列是所有列共享的状态：一根信号记住下标，读数行跟着它重建。
			hot := ui.NewSignal(-1)
			chart := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(26)), s.Gap(t.Space(1.5)), s.Align(s.Stretch))
			grow := kit.Ramp(700*time.Millisecond, ui.EaseOut)
			chart.Children(func() {
				for i, day := range days {
					col := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill)).Key(i)
					colHot := kit.Hover(col)
					target := float32(day.Count) / float32(peak)
					h := ui.AnimateTo(func() float32 { return target }, ui.Smooth)
					ink := ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.45 + 0.55*unit(colHot.Get())) }, ui.Snappy)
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
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Children(func() {
				for i, day := range days {
					kit.Muted(day.Label).Style(s.FontSize(t.Rem(0.65)), s.Grow(1), s.Basis(0), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true)).Key(i)
				}
			})
			ui.DynamicOn(hot.Get, func(idx int) {
				shown := len(days) - 1
				if idx >= 0 {
					shown = idx
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), 0, 0, 0)).Children(func() {
					kit.Numeric(number(days[shown].Count)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.3)), s.NoShrink(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
					kit.Muted(days[shown].Label).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
				})
			})
		})
	})
	return root
}

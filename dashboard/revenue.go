package dashboard

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RevenueOptions 给卡片配文案。
type RevenueOptions struct{ Title string }

// Revenue charts a period with its total; cue Select.
func Revenue(points []Point, currency string, period *string, periods []string, o RevenueOptions) ui.Element {
	c := ui.Current()
	if len(points) < 2 || currency == "" || period == nil || len(periods) == 0 {
		panic("dashboard: Revenue needs two points, a currency and periods")
	}
	unique("Revenue", periods)
	if slices.Index(periods, *period) < 0 {
		panic(fmt.Sprintf("dashboard: Revenue period %q is not among %q", *period, periods))
	}
	total := 0.0
	for _, p := range points {
		if p.Value < 0 || !finite(p.Value) {
			panic(fmt.Sprintf("dashboard: Revenue point %q needs a finite value of zero or more", p.Label))
		}
		total += p.Value
	}
	if !finite(total) {
		panic("dashboard: Revenue total overflows")
	}
	def(&o.Title, "Revenue")
	first, last := points[0].Value, points[len(points)-1].Value
	t := ui.Untrack(c.Theme)
	root := card()
	// 选中的档位放进信号，不能只读装配期的 *period：卡片自己不会重画，
	// SetChanged 也只是触发 OnChange，不重建子树，档位会僵在装配期那一档。
	at := ui.NewSignal(slices.Index(periods, *period))
	root.Children(func() {
		kit.CardHead("chart-line", o.Title, nil)
		ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(3), t.Space(3), 0, t.Space(3))).Children(func() {
			ui.DynamicOn(at.Get, func(sel int) {
				seg := ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(0.5)), s.Radius(999), s.Background(s.Palette.Surface))
				// 滑块坐在传进来的 sel 上：它是换档时重建出来的量，不是每帧读数，
				// 所以这里不套 AnimateTo，套了也只是建好就到终值。
				seg.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
					w := (r.W - t.Space(1)) / float32(len(periods))
					p.Fill(ui.Rect{X: r.X + t.Space(0.5) + float32(sel)*w, Y: r.Y + t.Space(0.5), W: w, H: r.H - t.Space(1)}, s.Palette.Background, 999)
				}))
				seg.Children(func() {
					for i, choice := range periods {
						on := i == sel
						b := kit.Press(ui.ButtonBase().Label(choice).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(t.Space(0.75), t.Space(1)), s.Radius(999)).Checked(on)).Key(choice)
						bHot := kit.Hover(b)

						// on 是重建那轮的量，bHot 才是悬停信号：写成 on || bHot.Get() 时选中
						// 那颗首轮就短路，信号没被订阅，所以先无条件读一次再判。
						b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
							hot := bHot.Get()
							return t.TextMuted.Mix(t.Text, unit(on || hot))
						}, ui.Snappy).Get))
						b.Children(func() {
							ui.Text(choice).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
						})
						b.OnClick(func() {
							if !on {
								*period = choice
								at.Set(i)
								sound.Play(sound.Select)
								kit.Log("Revenue", "period", "index", i)
							}
						})
					}
				})
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				typography.Money(total, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.6)), s.Grow(1), s.MinWidth(0)).
					ContentTransition(ui.ContentTransition{Numeric: true})
				if first > 0 {
					change := 100 * ((last - first) / first)
					if !finite(change) {
						panic("dashboard: Revenue change overflows")
					}
					deltaChip(fmt.Sprintf("%+.1f%%", change))
				}
			})
			series("Revenue", points, s.Palette.Accent).Style(s.Height(t.Space(30)))
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				kit.Muted(points[0].Label).Style(s.FontSize(t.Rem(0.7)), s.Grow(1)).ContentTransition(ui.ContentTransition{})
				kit.Muted(points[len(points)-1].Label).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
			})
		})
	})
	return root
}

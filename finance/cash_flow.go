package finance

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlowMonth is one month's incoming and outgoing cash.
type FlowMonth struct {
	Label   string
	In, Out float64
}

// CashFlowOptions word the card; Net takes the signed net.
type CashFlowOptions struct{ Title, In, Out, Net string }

// CashFlow charts monthly in and out; hover shows a month.
func CashFlow(months []FlowMonth, currency string, o CashFlowOptions) ui.Element {
	c := ui.Current()
	if len(months) == 0 || len(months) > 24 || currency == "" {
		panic("finance: CashFlow needs 1–24 months and a currency")
	}
	peak, in, out := 0.0, 0.0, 0.0
	for i, month := range months {
		if month.Label == "" || month.In < 0 || month.Out < 0 || !finite(month.In) || !finite(month.Out) ||
			slices.IndexFunc(months, func(m FlowMonth) bool { return m.Label == month.Label }) != i {
			panic(fmt.Sprintf("finance: CashFlow month %q needs a unique label and amounts of zero or more", month.Label))
		}
		peak = max(peak, month.In, month.Out)
		in += month.In
		out += month.Out
	}
	if !finite(in) || !finite(out) || !finite(in-out) {
		panic("finance: CashFlow totals overflow")
	}
	if peak == 0 {
		peak = 1
	}
	def(&o.Title, "Cash flow")
	def(&o.In, "In")
	def(&o.Out, "Out")
	def(&o.Net, "Net %s")
	t := ui.Untrack(c.Theme)
	// 指针停在哪个月：底部两个读数跟着它换，悬停进出写这条信号。
	hover := ui.NewSignal(-1)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("arrow-up-down", o.Title, func() {
			net := in - out
			sign := ""
			if net > 0 {
				sign = "+"
			}
			kit.Chip(fmt.Sprintf(o.Net, sign+moneyText(net, currency)), changeInk(t, net))
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Children(func() {
			chart := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(34)), s.Gap(t.Space(1)))
			// 柱子从底部长起来是一次性入场：相位由绘制自算，长满就不再索要帧。
			grow := kit.Ramp(800*time.Millisecond, ui.EaseOut)
			chart.Children(func() {
				for i, month := range months {
					col := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(1), 0), s.Radius(t.Radius)).Key(month.Label)
					colHot := kit.Hover(
						col)
					ui.Watch(colHot.Get, func(hot, _ bool) {
						if hot {
							hover.Set(i)
						} else if hover.Peek() == i {
							hover.Set(-1)
						}
					})
					col.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return s.Palette.SurfaceHover.Alpha(unit(colHot.Get()))
					}, ui.Snappy).Get))
					col.Children(func() {
						bars := ui.Box().Style(s.Width(s.Fill), s.Grow(1))
						bars.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
							k := grow(p)
							w := min(t.Space(3), r.W/3)
							x := r.X + r.W/2 - w - t.Space(0.25)
							for j, v := range []float64{month.In, month.Out} {
								h := max(t.Space(0.5), r.H*float32(v/peak)*k)
								ink := []s.Color{s.Palette.Success, s.Palette.Danger}[j]
								p.Fill(ui.Rect{X: x + float32(j)*(w+t.Space(0.5)), Y: r.Y + r.H - h, W: w, H: h}, ink, t.Space(0.75))
							}
						}))
						kit.Muted(month.Label).Style(s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.TextAlign(s.Center), s.SingleLine(true))
					})
				}
			})
			// 读数随悬停换月：ui.Dynamic 读 hover，指针一动就地重画这两格。
			ui.Dynamic(func() {
				shownIn, shownOut := in, out
				if i := hover.Get(); i >= 0 {
					shownIn, shownOut = months[i].In, months[i].Out
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
					for k, v := range []float64{shownIn, shownOut} {
						ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
							Surface)).Children(func() {
							ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.NoShrink(true), s.Radius(999), s.Background([]s.Color{s.Palette.Success, s.Palette.Danger}[k]))
							kit.Muted([]string{o.In, o.Out}[k]).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
							money(v, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.TextAlign(s.End), s.SingleLine(true)).
								ContentTransition(ui.ContentTransition{Numeric: true})
						}).Key(k)
					}
				})
			})
		})
	})
	return root
}

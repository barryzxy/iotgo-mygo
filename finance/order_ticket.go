package finance

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrderTicketOptions word the ticket.
type OrderTicketOptions struct{ Title, Quantity, Decrease, Increase, Buy, Sell, Price, Total string }

// OrderTicket sets a quantity, then buys or sells; cue Success.
func OrderTicket(quantity *int, price float64, currency string, o OrderTicketOptions) (root, buy, sell ui.Element) {
	c := ui.Current()
	if quantity == nil || *quantity < 1 || price <= 0 || !finite(price) || currency == "" || !finite(price*float64(*quantity)) {
		panic(fmt.Sprintf("finance: OrderTicket needs a quantity of one or more and a positive price, got %v", price))
	}
	def(&o.Title, "Place order")
	def(&o.Quantity, "Quantity")
	def(&o.Decrease, "Decrease")
	def(&o.Increase, "Increase")
	def(&o.Buy, "Buy")
	def(&o.Sell, "Sell")
	def(&o.Price, "Market price")
	def(&o.Total, "Estimated total")
	t := ui.Untrack(c.Theme)
	// 数量归宿主：镜成信号后，加减按钮的可用与否、数量与合计都读它，点一下就地换数，
	// 不再靠整张票据重装配。
	qty := ptrInt(quantity)
	root = kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	line := func(label string, body func()) {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			kit.Muted(label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
			body()
		})
	}
	act := func(name, glyph string, ink s.Color) ui.Element {
		b := kit.Press(ui.ButtonBase().Label(name).Style(s.Grow(1), s.Basis(0), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.TextColor(s.Palette.AccentText)))
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Mix(t.Text, 0.15*unit(bHot.Get())) }, ui.Snappy).Get))
		return b.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				ui.Text(name).Style(s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
	}
	root.Children(func() {
		kit.CardHead("arrow-left-right", o.Title, nil)
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Children(func() {
			line(o.Quantity, func() {
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
					for _, step := range []struct {
						name, glyph string
						delta       int
					}{{o.Decrease, "minus", -1}, {o.Increase, "plus", 1}} {
						// 能不能再按一步取决于此刻的数量：减到 1 就停，加到合计会溢出就停。
						can := func() bool {
							if step.delta < 0 {
								return qty.Get() > 1
							}
							return qty.Peek() < math.MaxInt && finite(price*float64(qty.Peek()+1))
						}
						b := kit.Press(ui.ButtonBase().Label(step.name).Tooltip(step.name).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Disabled(func() bool { return !can() })
						bHot := kit.Hover(
							b)

						b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get))
						b.Children(func() {
							ui.Icon(icon.Must(step.glyph)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
						})
						if step.delta < 0 {
							kit.Numeric(func() string { return strconv.Itoa(qty.Get()) }).Style(s.FontWeight(s.Bold), s.MinWidth(t.Space(8)), s.TextAlign(s.Center)).
								ContentTransition(ui.ContentTransition{Numeric: true})
						}
						b.OnClick(func() {
							if !can() {
								return
							}
							qty.Set(qty.Peek() + step.delta)
							sound.Play(sound.Tick)
							kit.Log("OrderTicket", "quantity", "value", qty.Peek())
						})
					}
				})
			})
			line(o.Price, func() {
				money(price, currency).Style(s.FontSize(t.Rem(0.9)), s.NoShrink(true))
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2.5), 0, 0, 0), s.BorderColor(s.Palette.
				Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				ui.Text(o.Total).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
				// 合计跟着数量走：包一层 Dynamic，数量一变就只重画这一个数。
				ui.Dynamic(func() {
					money(price*float64(qty.Get()), currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.15)), s.NoShrink(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
				buy = act(o.Buy, "arrow-up-right", s.Palette.Success)
				sell = act(o.Sell, "arrow-down-right", s.Palette.Danger)
			})
		})
	})
	buy.OnClick(func() {
		sound.Play(sound.Success)
		kit.Log("OrderTicket", "buy", "quantity", qty.Peek())
	})
	sell.OnClick(func() {
		sound.Play(sound.Success)
		kit.Log("OrderTicket", "sell", "quantity", qty.Peek())
	})
	return root, buy, sell
}

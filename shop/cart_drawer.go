package shop

import (
	"fmt"
	"math/big"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CartDrawerOptions word the drawer.
type CartDrawerOptions struct {
	Title, Empty, Subtotal, Checkout, Note string
}

// CartDrawer shows cart items, the subtotal and checkout; cue Open.
func CartDrawer(items []CartItem, currency string, checkout *bool, o CartDrawerOptions) (root, send ui.Element) {
	c := ui.Current()
	if checkout == nil || currency == "" {
		panic("shop: CartDrawer needs a currency and checkout state")
	}
	// Quantities may sum past int, so count wide.
	total, count := 0.0, new(big.Int)
	for _, item := range items {
		validProduct("CartDrawer", item.Product)
		if item.Quantity <= 0 || item.Quantity > item.Product.Stock {
			panic(fmt.Sprintf("shop: CartDrawer %q needs a quantity within stock", item.Product.Name))
		}
		total += item.Product.Price * float64(item.Quantity)
		count.Add(count, big.NewInt(int64(item.Quantity)))
	}
	def(&o.Title, "Your cart")
	def(&o.Empty, "Your cart is empty")
	def(&o.Subtotal, "Subtotal")
	def(&o.Checkout, "Checkout")
	def(&o.Note, "Shipping and taxes are added at checkout")
	t := ui.Untrack(c.Theme)
	root = kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleDialog).Label(o.Title)
	kit.Arrive(root, s.Transform{X: t.Space(4)}, 0)
	root.Children(func() {
		kit.CardHead("shopping-bag", o.Title, func() {
			kit.Chip(count.String(), s.Palette.Accent)
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2))).Children(func() {
			// items 是建件参数，空态与行列表都只在这张脸建出时排一次。
			if len(items) == 0 {
				ui.Column().Key("empty").Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(5))).Style(kit.Enter).Children(func() {
					ui.Icon(icon.Must("shopping-bag")).Style(s.Width(22), s.Height(22)).Style(s.TextColor(s.Palette.TextMuted))
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
				})
			}
			for i, item := range items {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1))).Key(i)
				kit.Stagger(root, row, i).Children(func() {
					if item.Product.Image != nil {
						ui.Image(item.Product.Image).Fit(ui.Cover).Style(s.Width(t.Space(12)), s.Height(t.Space(12))).Style(s.NoShrink(true), s.Radius(t.Radius))
					}
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Text(item.Product.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
						ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
							kit.Numeric(strconv.Itoa(item.Quantity)+" ×").Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
							money(item.Product.Price, currency).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
						})
					})
					money(item.Product.Price*float64(item.Quantity), currency).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold))
				})
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text(o.Subtotal).Style(s.FontWeight(s.Bold), s.Grow(1))
				money(total, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.05))).ContentTransition(ui.ContentTransition{Numeric: true})
			})
			kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.75)))
			send = kit.Press(ui.ButtonBase().Label(o.Checkout).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius))).Disabled(len(items) == 0).Key("checkout")
			// 悬停：底色加深与箭头前移都跟同一条 hover 信号，不再逐帧轮询 Hovered()。
			hover := wireHover(send)
			send.Style(s.TextColor(s.Palette.AccentText), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})).
				Style(s.Dynamic(func() s.Attr {
					if hover.Get() {
						return s.Background(t.AccentHover)
					}
					return s.Background(t.Accent)
				}))
			send.Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.Text(o.Checkout).Style(s.FontWeight(s.Bold), s.NoShrink(true))
					arrow := ui.Icon(icon.Must("arrow-right")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
					nudge := ui.AnimateTo(func() float32 { return t.Space(1) * unit(hover.Get()) }, ui.Snappy)
					arrow.Style(s.X(func() float32 { return nudge.Get() }), ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}))
				})
			})
		})
	})
	send.OnClick(func() {
		if len(items) > 0 {
			*checkout = true
			sound.Play(sound.Open)
			kit.Log("CartDrawer", "checkout", "items", len(items))
		}
	})
	return root, send
}

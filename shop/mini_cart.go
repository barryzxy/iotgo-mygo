package shop

import (
	"fmt"
	"math/big"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MiniCartOptions 文案化popover；Each 取 quantity and price.。
type MiniCartOptions struct{ Cart, Empty, Subtotal, Each, More string }

// MiniCart 是a counted bag opening the cart; cue Open。
func MiniCart(items []CartItem, currency string, open *bool, o MiniCartOptions) ui.Element {
	c := ui.Current()
	if open == nil || currency == "" {
		panic("shop: MiniCart needs a currency and open state")
	}
	total, count := 0.0, new(big.Int)
	for i, item := range items {
		validProduct("MiniCart", item.Product)
		if item.Quantity <= 0 || item.Quantity > item.Product.Stock ||
			slices.IndexFunc(items, func(x CartItem) bool { return x.Product.Name == item.Product.Name }) != i {
			panic(fmt.Sprintf("shop: MiniCart %q needs a unique line with a quantity within stock", item.Product.Name))
		}
		total += item.Product.Price * float64(item.Quantity)
		count.Add(count, big.NewInt(int64(item.Quantity)))
	}
	def(&o.Cart, "Cart")
	def(&o.Empty, "Your cart is empty")
	def(&o.Subtotal, "Subtotal")
	def(&o.Each, "%d × %s")
	def(&o.More, "99+")
	badge := count.String()
	if count.Cmp(big.NewInt(99)) > 0 {
		badge = o.More
	}
	t := ui.Untrack(c.Theme)
	// 开合住信号：ptrBool 写回宿主 *open，PopoverBase 靠它显隐并处理外部关闭（Esc/点击外部）。
	openSig := ptrBool(open)
	kit.TrackOpen(openSig)
	// 无论从按钮还是外部关闭，落回 false 时都补一声 Close，与旧 Dismissed 行为一致。
	// 走 kit.WhenMoved 而不是 ui.Watch：openSig 是宿主指针的镜像，装配那一趟它可能已经
	// 开着，比零值等于把「本来就开着」当成刚发生的一次翻动。
	kit.WhenMoved(openSig.Get, func(v, _ bool) {
		if !v {
			sound.Play(sound.Close)
			kit.Log("MiniCart", "dismissed")
		}
	})
	root := ui.Box().Style(s.AlignSelf(s.Start))
	root.Children(func() {
		b := kit.Press(ui.ButtonBase().Label(o.Cart).Tooltip(o.Cart).Style(s.Width(t.Space(11)), s.Height(t.Space(11))).Style(s.Radius(999)))
		hover := wireHover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Surface.Mix(t.SurfaceHover, unit(hover.Get() || openSig.Get())) }, ui.Snappy).Get))
		b.Children(func() {
			ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Icon(icon.Must("shopping-bag")).Style(s.Width(18), s.Height(18)).Style(s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.Center), s.JustifySelf(s.Center))
				// items 建件时即定，count 是其纯函数，if 跑一次没问题。
				if count.Sign() > 0 {
					pill := kit.Numeric(badge).Style(s.FontSize(t.Rem(0.65)), s.FontWeight(s.Bold), s.MinWidth(t.Space(4.5)), s.TextAlign(s.Center), s.Padding(t.Space(0.25), t.Space(1)), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.Start), s.JustifySelf(s.End)).ContentTransition(ui.ContentTransition{Numeric: true})
					kit.Arrive(pill, s.Transform{Scale: 0.5}, 0)
				}
			})
		})
		b.OnClick(func() {
			next := !openSig.Get()
			openSig.Set(next)
			if next {
				sound.Play(sound.Open)
			}
			kit.Log("MiniCart", "toggled", "open", next)
		})
		ui.PopoverBase(b, openSig, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.Width(t.Space(76))).Style(s.Gap(t.Space(2))).Style(s.Padding(t.Space(3))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			kit.Arrive(panel, s.Transform{Scale: 0.95, Y: -t.Space(1)}, 0)
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				ui.Text(o.Cart).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
				kit.Chip(count.String(), s.Palette.Accent)
			})
			if len(items) == 0 {
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(4), 0), s.TextColor(s.Palette.TextMuted)).Children(func() {
					ui.Icon(icon.Must("shopping-bag")).Style(s.Width(24), s.Height(24))
					ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
				})
				return
			}
			list := ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(72)), s.Gap(t.Space(2)))
			list.Children(func() {
				for i, item := range items {
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Key(item.Product.Name)
					kit.Stagger(list, row, i).Children(func() {
						thumb(item.Product.Image, t.Space(10))
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							ui.Text(item.Product.Name).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
							kit.Muted(fmt.Sprintf(o.Each, item.Quantity, moneyText(item.Product.Price, currency))).Style(s.FontSize(t.Rem(0.75)))
						})
						money(item.Product.Price*float64(item.Quantity), currency).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				}
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2), 0, 0, 0), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				ui.Text(o.Subtotal).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
				money(total, currency).Style(s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
	})
	return root
}

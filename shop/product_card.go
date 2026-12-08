package shop

import (
	"fmt"
	"math"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProductCardOptions word the card.
type ProductCardOptions struct {
	Add, Added, SoldOut string
	// Sale words the badge, "%d" taking the percent off.
	Sale string
}

// ProductCard shows image, price, rating and add; cue Pop.
func ProductCard(p Product, currency string, added *bool, o ProductCardOptions) (root, add ui.Element) {
	c := ui.Current()
	validProduct("ProductCard", p)
	if p.Image == nil || added == nil {
		panic(fmt.Sprintf("shop: ProductCard %q needs an image and bound state", p.Name))
	}
	def(&o.Add, "Add to cart")
	def(&o.Added, "Added")
	def(&o.SoldOut, "Sold out")
	def(&o.Sale, "-%d%%")
	t := ui.Untrack(c.Theme)
	// added 住信号：点击后卡片不重建，按钮的脸随信号换字形与配色。
	addedSig := ptrBool(added)
	root = kit.Lift(kit.Card().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(p.Name))
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	// 悬停放大：hover 走 wireHover，缩放随动画值反应式绑定（1.0 里 transform 是样式属性）。
	hover := wireHover(root)
	zoom := ui.AnimateTo(func() float32 { return unit(hover.Get()) }, ui.Smooth)
	root.Children(func() {
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
			ui.Image(p.Image).Fit(ui.Cover).Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.AspectRatio(4.0/3)).
				Style(s.ScaleX(func() float32 { return 1 + 0.06*zoom.Get() }), s.ScaleY(func() float32 { return 1 + 0.06*zoom.Get() }))
			if off := percentOff(p.Price, p.OldPrice); p.OldPrice > p.Price && off > 0 {
				ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.Start), s.JustifySelf(s.Start), s.Margin(t.Space(2))).Children(func() {
					SaleBadge(off, SaleBadgeOptions{Format: o.Sale})
				})
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(3))).Children(func() {
			if p.Brand != "" {
				kit.Muted(p.Brand).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold))
			}
			ui.Text(p.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
			if p.Reviews > 0 {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					stars(p.Rating, t.Space(3))
					kit.Muted("(" + strconv.Itoa(p.Reviews) + ")").Style(s.FontSize(t.Rem(0.7)))
				})
			}
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.End)).Children(func() {
				money(p.Price, currency).Style(s.FontWeight(s.Bold))
				if p.OldPrice > p.Price {
					money(p.OldPrice, currency).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.Strikethrough(true))
				}
			})
			// 按钮脸随 added 信号换文案；库存为 0 是静态的售罄态，字形固定。
			name := func() string {
				switch {
				case p.Stock == 0:
					return o.SoldOut
				case addedSig.Get():
					return o.Added
				}
				return o.Add
			}
			star := func(glyph string) {
				ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).ContentTransition(ui.ContentTransition{})
			}
			add = kit.Press(ui.ButtonBase().Label(name).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius))).Disabled(func() bool { return p.Stock == 0 }).Key("add")
			addHover := wireHover(add)
			add.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Accent.Mix(t.AccentHover, unit(addHover.Get())).Mix(t.Success, unit(addedSig.Get()))
			}, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					switch {
					case p.Stock == 0:
						star("ban")
					default:
						ui.Show(addedSig.Get, func() { star("check") }, func() { star("shopping-bag") })
					}
					ui.Text(name).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
				})
			})
		})
	})
	add.OnClick(func() {
		if p.Stock > 0 && !addedSig.Peek() {
			addedSig.Set(true)
			sound.Play(sound.Pop)
			kit.Log("ProductCard", "added")
		}
	})
	return root, add
}

// percentOff is the whole percent saved, rounded down.
func percentOff(price, old float64) int {
	if old <= price {
		return 0
	}
	return min(100, int(math.Floor((old-price)/old*100+1e-9)))
}

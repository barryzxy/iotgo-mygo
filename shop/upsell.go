package shop

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UpsellOptions word the add buttons, "%s" taking the product name.
type UpsellOptions struct{ Add, Added string }

// Upsell is a row of related products; cue Pop.
func Upsell(label string, products []Product, currency string, added *[]bool, o UpsellOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(products) == 0 || currency == "" || added == nil || len(*added) != len(products) {
		panic(fmt.Sprintf("shop: Upsell %q needs products, a currency and one added flag each", label))
	}
	for i, p := range products {
		validProduct("Upsell", p)
		if p.Image == nil || slices.IndexFunc(products, func(q Product) bool { return q.Name == p.Name }) != i {
			panic(fmt.Sprintf("shop: Upsell %q product %q needs an image and a unique name", label, p.Name))
		}
	}
	def(&o.Add, "Add %s")
	def(&o.Added, "Added %s")
	t := ui.Untrack(c.Theme)
	// 每款的“已加入”标志住切片信号：加号变勾、按钮名、弹跳缩放都跟着点选反应，写回宿主 *[]bool。
	flags := ptrBoolSlice(added)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2.5))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
			ui.Icon(icon.Must("sparkles")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.Accent))
			ui.Text(label).Style(style.FontWeight(style.Bold), style.NoShrink(true))
		})
		row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)))
		row.Children(func() {
			for i, p := range products {
				on := func() bool { return flags.Get()[i] }
				card := ui.Column().Key(p.Name).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(1)), style.Padding(0, 0, t.Space(2), 0), style.Radius(t.Radius), style.Overflow(style.Clip), style.BorderWidth(1), style.BorderColor(style.Palette.
					Border))
				var b ui.Element
				kit.Stagger(row, card, i).Children(func() {
					ui.Box().Style(style.Columns(style.Repeat(1, style.Fr(1))), style.Width(style.Fill)).Children(func() {
						ui.Image(p.Image).Fit(ui.Cover).Style(style.ColumnStart(1), style.RowStart(1), style.Width(style.Fill), style.AspectRatio(1))
						btnLabel := ui.NewMemo(func() string {
							if on() {
								return fmt.Sprintf(o.Added, p.Name)
							}
							return fmt.Sprintf(o.Add, p.Name)
						})
						b = kit.Press(ui.ButtonBase().Label(btnLabel.Get).Tooltip(btnLabel.Get).Style(style.ColumnStart(1), style.RowStart(1), style.AlignSelf(style.End), style.JustifySelf(style.End), style.Margin(t.Space(1.5)), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.12)}), style.TextColor(style.Palette.
							AccentText)).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Checked(on).Disabled(p.Stock == 0),
						)
						hover := wireHover(b)
						b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.AccentHover, unit(hover.Get())).Mix(t.Success, unit(on())) }, ui.Snappy).Get))
						pop := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
						iconStyle := func() style.Attr {
							v := max(0, pop.Get())
							s := 1 + 0.8*v*(1-v)
							return style.Of(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx), style.ScaleX(s), style.ScaleY(s))
						}
						b.Children(func() {
							// 缩放随 pop 逐帧变，交给 Dynamic 让属性自己重算：在 Show 的分支里
							// eager 读 pop 会被 1.0 记成「读一次就再也不跟」，整颗图标就不弹了。
							ui.Show(on, func() {
								ui.Icon(icon.Must("check")).Style(style.Dynamic(iconStyle)).ContentTransition(ui.ContentTransition{})
							}, func() {
								ui.Icon(icon.Must("plus")).Style(style.Dynamic(iconStyle)).ContentTransition(ui.ContentTransition{})
							})
						})
					})
					ui.Text(p.Name).Style(style.FontSize(t.Rem(0.8)), style.Padding(0, t.Space(2)), style.Width(style.Fill), style.SingleLine(true))
					money(p.Price, currency).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.85)), style.Padding(0, t.Space(2)))
				})
				b.OnClick(func() {
					if !on() && p.Stock > 0 {
						f := slices.Clone(flags.Get())
						f[i] = true
						flags.Set(f)
						sound.Play(sound.Pop)
						kit.Log("Upsell", "added", "index", i)
					}
				})
			}
		})
	})
	return root
}

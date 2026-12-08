package shop

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CartIconOptions name the cart; Items words the count aloud.
type CartIconOptions struct{ Label, Items string }

// bumpTime is how long a new count enlarges the badge.
const bumpTime = 120 * time.Millisecond

// CartIcon is a bag whose count badge rolls and bumps. count is the host's int,
// as Categories takes its selection: 1.0's view runs once, so a number that
// moves has to arrive through a signal rather than a fresh build.
func CartIcon(count *int, o CartIconOptions) ui.Element {
	c := ui.Current()
	if count == nil || *count < 0 {
		panic(fmt.Sprintf("shop: CartIcon needs a count of 0 or more, got %v", count))
	}
	def(&o.Label, "Cart")
	def(&o.Items, "%s, %d items")
	t := ui.Untrack(c.Theme)
	// n 镜像宿主的 *int：角标进出与数字都读它，宿主改数不再是一轮重绘。
	n := ptrInt(count)
	// bump 是换数那一下的放大；last 记下已画过的数，建件时那一轮只记账不弹，
	// 免得角标一出生就为一个谁也没改的数跳一下。
	bump := ui.NewAnimated(0, ui.Bouncy)
	last := n.Peek()
	ui.Watch(n.Get, func(v, _ int) {
		if v == last {
			return
		}
		last = v
		bump.Set(1)
		// 弹起来到点落回：1.0 的 c.After 带回调，回调只推进信号。
		cancel := c.After(bumpTime, func() { bump.Set(0) })
		ui.OnCleanup(cancel)
	})
	// 名字读一次：Label 只收纯字符串，跟着数量走的是下面那颗角标。
	root := ui.Box().Style(style.Columns(style.Repeat(1, style.Fr(1))), style.AlignSelf(style.Start)).Style(style.Width(t.Space(11)), style.Height(t.Space(11))).Role(ui.RoleGroup).Label(fmt.Sprintf(o.Items, o.Label, n.Peek()))
	root.Children(func() {
		ui.Box().Style(style.ColumnStart(1), style.RowStart(1), style.AlignSelf(style.End), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(style.Palette.Surface)).Style(style.Width(t.Space(10)), style.Height(t.Space(10))).
			Children(func() {
				ui.Icon(icon.Must("shopping-bag")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
			})
		// 角标进出跟数量走：nu 是进出的弹簧，换数那一下由 bump 叠在上面。
		ui.Show(func() bool { return n.Get() > 0 }, func() {
			badge := ui.Box().Style(style.ColumnStart(1), style.RowStart(1), style.AlignSelf(style.Start), style.JustifySelf(style.End), style.MinWidth(t.Space(5)), style.Height(t.Space(5)), style.Padding(0, t.Space(1.25)), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(style.Palette.Accent), style.TextColor(style.Palette.AccentText), style.BorderWidth(t.Space(0.5)), style.BorderColor(style.Palette.Background)).Key("badge")
			nu := ui.AnimateTo(func() float32 { return unit(n.Get() > 0) }, ui.Bouncy)
			scale := func() float32 { return max(0, nu.Get()) * (1 + 0.35*bump.Get()) }
			badge.Style(style.ScaleX(scale), style.ScaleY(scale)).Children(func() {
				ui.Text(func() string {
					if v := n.Get(); v <= 99 {
						return strconv.Itoa(v)
					}
					return "99+"
				}).Style(style.FontSize(t.Rem(0.65)), style.FontWeight(style.Bold), style.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
	})
	return root
}

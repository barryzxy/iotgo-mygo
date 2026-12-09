package shop

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CartRowOptions word the row's controls; Each takes the unit price.
type CartRowOptions struct{ Decrease, Increase, Remove, Each string }

// CartRow edits a line's quantity or collapses out; cue Delete.
func CartRow(item *CartItem, currency string, removed *bool, o CartRowOptions) ui.Element {
	c := ui.Current()
	if item == nil || removed == nil {
		panic("shop: CartRow needs an item and state")
	}
	validProduct("CartRow", item.Product)
	if item.Product.Image == nil || item.Quantity <= 0 || item.Quantity > item.Product.Stock {
		panic(fmt.Sprintf("shop: CartRow %q needs an image and a quantity within stock", item.Product.Name))
	}
	def(&o.Decrease, "Decrease")
	def(&o.Increase, "Increase")
	def(&o.Remove, "Remove")
	def(&o.Each, "%s each")
	t := ui.Untrack(c.Theme)
	// 数量与移除态都住信号：stepper 的禁用、行尾金额、退场都跟着它们走；
	// 变更经 Watch 镜像回宿主的 *CartItem / *bool，保持旧 API 的指针语义。
	qty := ui.NewSignal(item.Quantity)
	ui.Watch(qty.Get, func(v, _ int) { item.Quantity = v })
	gone := ptrBool(removed)
	// 退场塌缩挂在 root 上：父级把 removed 置真、撤下这行时由 s.Exit 播动画，
	// 本行不自行隐藏子内容（撤挂载是父级的决定）。
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(2.5))).Role(ui.RoleGroup).Label(item.Product.Name).
		Style(s.Exit(s.Collapse(true)), ui.Animate(&ui.Transition{Position: true, Size: true, Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}))
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Style(s.Direction(s.Horizontal)).Style(s.Align(s.Center)).Children(func() {
		ui.Image(item.Product.Image).Fit(ui.Cover).Style(s.Width(t.Space(14)), s.Height(t.Space(14))).Style(s.NoShrink(true), s.Radius(t.Radius))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			if item.Product.Brand != "" {
				kit.Muted(item.Product.Brand).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold))
			}
			ui.Text(item.Product.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
			kit.Muted(fmt.Sprintf(o.Each, moneyText(item.Product.Price, currency))).Style(s.FontSize(t.Rem(0.75)))
		})
		// stepper 自绘那枚加减药丸并接上 qty 信号，返回的两颗按钮已在药丸里落位，无需再接管。
		stepper(qty, func() int { return item.Product.Stock }, o.Decrease, o.Increase)
		// 加减的提示音与日志挂 stepper 的信号上，不再轮询 Clicked()。
		// qty 是按 item.Quantity 播种的，装配那一趟它就带着行里已有的数量：拿
		// ui.Watch 的零值 prev 比，宿主重装配整张购物车时每行补一声 Tick。
		kit.WhenMoved(qty.Get, func(v, _ int) {
			sound.Play(sound.Tick)
			kit.Log("CartRow", "quantity", "value", v)
		})
		line := ui.NewMemoFunc(func() float64 { return item.Product.Price * float64(qty.Get()) }, func(a, b float64) bool { return a == b })
		moneyLive(line, currency).Style(s.FontWeight(s.Bold), s.MinWidth(t.Space(20)), s.TextAlign(s.End)).
			ContentTransition(ui.ContentTransition{Numeric: true})
		remove := kit.Press(ui.ButtonBase().Label(o.Remove).Tooltip(o.Remove).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
		// 悬停把灰字染成危险色、垫上淡红底：两层都是 hover 信号的绑定式属性。
		hover := wireHover(remove)
		remove.Style(s.Dynamic(func() s.Attr {
			if hover.Get() {
				return s.Of(s.TextColor(t.Danger), s.Background(t.Danger.Alpha(0.12)))
			}
			return s.Of(s.TextColor(t.TextMuted), s.Background(s.Color{}))
		}), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})).
			Children(func() { ui.Icon(icon.Must("trash-2")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
		remove.OnClick(func() {
			gone.Set(true)
			sound.Play(sound.Delete)
			kit.Log("CartRow", "removed")
		})
	})
	return root
}

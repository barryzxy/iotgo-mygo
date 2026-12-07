package shop

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CartIconOptions name the cart; Items words the count aloud.
type CartIconOptions struct{ Label, Items string }

// bumpTime is how long a new count enlarges the badge.
const bumpTime = 120 * time.Millisecond

// CartIcon is a bag whose count badge rolls and bumps.
func CartIcon(count int, o CartIconOptions) ui.Element {
	c := ui.Current()
	if count < 0 {
		panic(fmt.Sprintf("shop: CartIcon count %d must not be negative", count))
	}
	def(&o.Label, "Cart")
	def(&o.Items, "%s, %d items")
	t := c.Theme()
	root := ui.Box().Style(style.Columns(style.Repeat(1, style.Fr(1))), style.AlignSelf(style.Start)).Style(style.Width(t.Space(11)), style.Height(t.Space(11))).Role(ui.RoleGroup).Label(fmt.Sprintf(o.Items, o.Label, count))
	// count 是建件参数（宿主重绘时传新值），last 记下上一次的脸是否在换数：
	// 换数即 big，角标弹一下；旧 ui.Local 收编为组件内信号。
	last := ui.NewSignal(count)
	bumped := ui.NewSignal(time.Time{})
	if count != last.Peek() {
		last.Set(count)
		bumped.Set(c.Now())
	}
	big := !bumped.Peek().IsZero() && c.Now().Sub(bumped.Peek()) < bumpTime
	if big {
		// 到点后重绘一次让角标落回；1.0 的 c.After 带回调，回调只推进信号。
		cancel := c.After(bumpTime-c.Now().Sub(bumped.Peek()), func() { bumped.Set(time.Time{}) })
		ui.OnCleanup(cancel)
	}
	root.Children(func() {
		ui.Box().Style(style.ColumnStart(1), style.RowStart(1), style.AlignSelf(style.End), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(style.Palette.Surface)).Style(style.Width(t.Space(10)), style.Height(t.Space(10))).
			Children(func() { ui.Icon(icon.Must("shopping-bag")).Style(style.Width(20), style.Height(20)) })
		if count == 0 {
			return
		}
		// 入场弹跳走 kit.Pop（1.0 的 Enter/Exit 属性束），放大小走动画值。
		badge := ui.Box().Style(style.ColumnStart(1), style.RowStart(1), style.AlignSelf(style.Start), style.JustifySelf(style.End), style.MinWidth(t.Space(5)), style.Height(t.Space(5)), style.Padding(0, t.Space(1.25)), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(style.Palette.Accent), style.TextColor(style.Palette.AccentText), style.BorderWidth(t.Space(0.5)), style.BorderColor(style.Palette.Background)).
			Style(kit.Pop).Key("badge")
		s := ui.AnimateTo(func() float32 { return 1 + 0.35*unit(big) }, ui.Bouncy)
		kit.Arrive(badge.Style(style.ScaleX(func() float32 { return max(0, s.Get()) }), style.ScaleY(func() float32 { return max(0, s.Get()) })), style.Transform{Scale: 0.6}, 0).Children(func() {
			label := strconv.Itoa(count)
			if count > 99 {
				label = "99+"
			}
			ui.Text(label).Style(style.FontSize(t.Rem(0.65)), style.FontWeight(style.Bold), style.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
	})
	return root
}

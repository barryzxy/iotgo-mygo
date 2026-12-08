package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrderStage is one order tracking stage.
type OrderStage uint8

// Order stages.
const (
	Placed OrderStage = iota
	Packed
	Shipped
	Delivered
)

// OrderStatusOptions name the stages; Dates sit under them.
type OrderStatusOptions struct {
	Placed, Packed, Shipped, Delivered string
	Dates                              [4]string
}

var stageGlyphs = [...]string{"receipt", "package", "truck", "house"}

func stageNames(o *OrderStatusOptions) [4]string {
	def(&o.Placed, "Placed")
	def(&o.Packed, "Packed")
	def(&o.Shipped, "Shipped")
	def(&o.Delivered, "Delivered")
	return [4]string{o.Placed, o.Packed, o.Shipped, o.Delivered}
}

func stageInk(t *ui.Theme, s OrderStage) style.Color {
	return [...]style.Color{t.TextMuted, t.Warning, t.Accent, t.Success}[s]
}

// OrderStatus tracks an order through icon steps and filling lines.
func OrderStatus(current OrderStage, o OrderStatusOptions) ui.Element {
	c := ui.Current()
	if current > Delivered {
		panic(fmt.Sprintf("shop: OrderStatus needs a stage up to Delivered, got %d", current))
	}
	names := stageNames(&o)
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(style.Width(style.Fill), style.Align(style.Start)).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, name := range names {
			s := OrderStage(i)
			if i > 0 {
				line := ui.Box().Style(style.Grow(1), style.Height(t.Space(0.5)), style.Margin(t.Space(4.25), t.Space(1), 0, t.Space(1)), style.Radius(999), style.Background(style.Palette.Border))
				// 连接线从 0 生长到是否已过站：ui.AnimateTo 初值即目标不会生长，故 NewAnimated(0)+Animate。
				fill := ui.NewAnimated(0, ui.Smooth)
				fill.Animate(unit(s <= current), ui.Smooth)
				line.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill.Get(), H: r.H}, style.Palette.Success, 999)
				}))
			}
			done, on := s < current, s == current
			step := ui.Column().Key(s).Style(style.NoShrink(true), style.Gap(t.Space(1.5)), style.Align(style.Center))
			kit.Arrive(step, style.Transform{Y: t.Space(1)}, time.Duration(i)*60*time.Millisecond).Children(func() {
				dot := ui.Box().Style(style.Width(t.Space(9)), style.Height(t.Space(9))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999))
				dot.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Surface.Mix(t.Success, unit(done)).Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
				dot.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.TextMuted.Mix(t.AccentText, unit(done || on)) }, ui.Snappy).Get))
				// 选中圆环：宽度不能在 1.0 绑动画值（s.BorderWidth 只收常量），此处 current 恒定，直接按 on 取静态宽度。
				dot.Style(style.BorderWidth(t.Space(1)*unit(on)), style.BorderColor(style.Palette.Accent.Alpha(0.2)))
				glyph := stageGlyphs[i]
				if done {
					glyph = "check"
				}
				dot.Children(func() {
					ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				label := ui.Text(name).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
				switch {
				case on:
					// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
					label.Style(style.FontWeight(style.Bold))
				case !done:
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					label.Style(style.TextColor(style.Palette.TextMuted))
				}
				if o.Dates[i] != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Dates[i]).Style(style.FontSize(t.Rem(0.7)), style.NoShrink(true))
				}
			})
		}
	})
	return root
}

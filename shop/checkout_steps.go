package shop

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CheckoutStep is one checkout stage.
type CheckoutStep uint8

// Checkout stages.
const (
	Cart CheckoutStep = iota
	Shipping
	Payment
	Done
)

// CheckoutStepsOptions name the stages.
type CheckoutStepsOptions struct{ Cart, Shipping, Payment, Done string }

// CheckoutSteps steps through checkout, done stages checked; cue Tick.
func CheckoutSteps(current *CheckoutStep, o CheckoutStepsOptions) ui.Element {
	c := ui.Current()
	if current == nil || *current > Done {
		panic("shop: CheckoutSteps needs a known step")
	}
	def(&o.Cart, "Cart")
	def(&o.Shipping, "Shipping")
	def(&o.Payment, "Payment")
	def(&o.Done, "Done")
	t := ui.Untrack(c.Theme)
	names := [...]string{o.Cart, o.Shipping, o.Payment, o.Done}
	// 当前步骤住信号，连接线填充、圆点描边、名称粗细都随点击反应，并写回宿主的 *CheckoutStep。
	cur := ui.NewSignal(*current)
	ui.Watch(cur.Get, func(v, _ CheckoutStep) { *current = v })
	root := ui.Row().Style(s.Width(s.Fill), s.Align(s.Start)).FocusGroup(ui.Horizontal).Role(ui.RoleGroup)
	root.Children(func() {
		for i, name := range names {
			step := CheckoutStep(i)
			done, on := func() bool { return step < cur.Get() }, func() bool { return step == cur.Get() }
			if i > 0 {
				line := ui.Box().Style(s.Grow(1), s.Height(t.Space(0.5)), s.Margin(t.Space(4), t.Space(1), 0, t.Space(1)), s.Radius(999), s.Background(s.Palette.Border))
				fill := ui.AnimateTo(func() float32 { return unit(step <= cur.Get()) }, ui.Smooth)
				line.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill.Get(), H: r.H}, s.Palette.Accent, 999)
				}))
			}
			b := kit.Press(ui.ButtonBase().Label(name).Style(s.Direction(s.Vertical), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1)), s.Radius(t.Radius)).Checked(on)).Key(step)
			hover := wireHover(b)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(hover.Get() && !on())) }, ui.Snappy).Get))
			b.Children(func() {
				dot := ui.Box().Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999))
				dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Surface.Mix(t.Accent, unit(done() || on())) }, ui.Snappy).Get))
				dot.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.AccentText, unit(done() || on())) }, ui.Snappy).Get))
				// 选中光环：宽度不能在 1.0 里绑动画值（s.BorderWidth 只收常量），
				// 改成固定宽度、让描边透明度随 on 生长，视觉等价且可平滑过渡。
				dot.Style(s.BorderWidth(t.Space(0.75)), s.BorderColor(ui.AnimateColorTo(func() s.Color {
					return s.Palette.Accent.Alpha(0.25 * unit(on()))
				}, ui.Snappy).Get))
				dot.Children(func() {
					ui.Show(done, func() {
						ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
					}, func() {
						ui.Text(strconv.Itoa(i+1)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold))
					})
				})
				txt := ui.Text(name).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
				txt.Style(s.Dynamic(func() s.Attr {
					if on() {
						return s.FontWeight(s.Bold)
					}
					return s.TextColor(s.Palette.TextMuted)
				}))
			})
			b.OnClick(func() {
				if !on() {
					cur.Set(step)
					sound.Play(sound.Tick)
					kit.Log("CheckoutSteps", "step", "value", int(step))
				}
			})
		}
	})
	return root
}

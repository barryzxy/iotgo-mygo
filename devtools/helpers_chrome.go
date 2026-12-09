package devtools

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// glyph 是 Lucide 图标，边长 size DIP 的正方形。
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// card 是共用的入场卡片表面。
func card() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius*1.5), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Background), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.Palette.
		Text.Alpha(0.06)}))
	return kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
}

// tile 是tinted icon square。
func tile(mark string, ink style.Color, size float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink))
	return box.Children(func() { glyph(mark, size*0.5) })
}

// empty 是居中空列表状态。
func empty(mark, text string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(6), t.Space(3)))
	kit.Arrive(col, style.Transform{Scale: 0.9}, 0).Children(func() {
		tile(mark, style.Palette.TextMuted, t.Space(10))
		kit.Muted(text).Style(style.FontSize(t.Rem(0.85)))
	})
}

// meter 是bar filled to share in ink。
func meter(share float32, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(1.5)), style.Radius(999), style.Background(style.Palette.SurfaceHover))
	grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	frac := max(0, min(1, share))
	// 填充比例是动画读数：Draw 里用 Peek，靠 follow 每变一步重画一次。
	w := ui.AnimateTo(func() float32 { return frac }, ui.Smooth)
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * grow.Peek() * w.Peek(), H: r.H}, ink, 999)
	}))
	follow(bar, grow, w)
	return bar
}

// 跟随 repaints el whenever animation moves: 绘制 读取 用 Peek,
// 并 nothing 跟随 it unless repaint 是 asked 为.
func follow(el ui.Element, anims ...*ui.Animated) {
	for _, a := range anims {
		ui.Watch(a.Get, func(_, _ float32) { el.Repaint() })
	}
}

// track 是switch drawing with a sliding knob; hover arrives as a read。
// so colors 跟随 it 转而 的 freezing at assembly.
func track(on bool, hover func() bool) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := ui.Box().Style(style.Width(t.Space(9)), style.Height(t.Space(5))).Style(style.NoShrink(true), style.Radius(999))
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.SurfaceHover.Mix(t.Border, 0.6*unit(hover())).Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
	// 滑块位置交给布局逐帧求值：Draw 拿不到信号的追随，属性绑定才会。
	x := ui.AnimateTo(func() float32 { return unit(on) }, ui.Snappy)
	pad := t.Space(0.5)
	b.Children(func() {
		ui.Box().Style(style.Width(t.Space(4)), style.Height(t.Space(4)), style.Radius(999),
			style.Background(style.Palette.Background), style.Position(style.Absolute), style.Top(pad)).
			Style(style.Left(func() float32 { return pad + x.Get()*t.Space(5) }))
	})
}

// outline 是bordered action with an icon。
func outline(label, text, mark string, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius), style.NoShrink(true)))
	hot := wireHover(b)
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(ink.Alpha(0.1), unit(hot.Get())) }, ui.Snappy).Get))
	b.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(ink, unit(hot.Get())*0.6) }, ui.Snappy).Get)).Style(style.TextColor(ink))
	return b.Children(func() {
		ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
			glyph(mark, 14)
			ui.Text(text).Style(style.FontSize(t.Rem(0.78)), style.FontWeight(style.Bold), style.NoShrink(true))
		})
	})
}

// wireHover 跟踪指针悬停供动画样式使用。
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}

// watchBack 读取 宿主's 字段 在 frames 右 之后 assembly,
// storing what it finds in sig: 1.0 视图 是 made 一次, so 字段
// 应用 wrote around making 仍 reaches 每个 binding. loop
// stops 首 time 帧 finds nothing 新: holding one 打开 just 到
// look 为 写入 nobody announced would 从不 let window idle.
func watchBack[T any](sig *ui.Signal[T], read func() T, same func(a, b T) bool) {
	ui.OnFrame(func(ui.Frame) bool {
		v := read()
		if same(sig.Peek(), v) {
			return false
		}
		sig.Set(v)
		return true
	})
}

// ptrValue 镜像 宿主 *T in signal, writing back as signal moves:
// component owns 点击, 宿主 owns 字段.
func ptrValue[T comparable](ptr *T, what string) *ui.Signal[T] {
	if ptr == nil {
		panic("devtools: nil " + what + " state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ T) { *ptr = v })
	watchBack(sig, func() T { return *ptr }, func(a, b T) bool { return a == b })
	return sig
}

// ptrString 镜像 宿主 *string in signal.
func ptrString(ptr *string) *ui.Signal[string] { return ptrValue(ptr, "string") }

// ptrBool 镜像 宿主 *bool in signal.
func ptrBool(ptr *bool) *ui.Signal[bool] { return ptrValue(ptr, "bool") }

// Package home 放智能家居组件。
package home

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ---------- Signal-Bridge 实用程序（1.0 迁移）----------

// ptr 以反应式信号的形式双向镜像主机指针。
// 在组件内读取使用 sig.Get()；从处理程序写入使用 sig.Set()。
// 16 毫秒的自调度定时器将主机端指针写回信号，
// 这样，在一次Frame()中就能检测到对*p进行变异的测试和外部goroutine。
func ptr[T comparable](p *T) *ui.Signal[T] {
	sig := ui.NewSignal(*p)
	// 信号→主机：立即将组件写入内容传播回指针。
	ui.Watch(sig.Get, func(v, _ T) { *p = v })
	// 主机→信号：每 16 毫秒轮询一次指针（60 fps 时为一帧）。
	kit.EveryTick(func() {
		if v := *p; v != sig.Peek() {
			sig.Set(v)
		}
	})
	return sig
}

// wireHover 使用 1.0 OnHover 回调将悬停状态作为信号进行跟踪。
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}

// hostKey 以 16 毫秒的间隔轮询主机派生的可比指纹。
// 当值发生变化时，信号会触发，唤醒 ui.DynamicOn 以重建子树。
func hostKey[T comparable](read func() T) *ui.Signal[T] {
	k := ui.NewSignal(read())
	kit.EveryTick(func() {
		if v := read(); v != k.Peek() {
			k.Set(v)
		}
	})
	return k
}

// ---------- 基本助手 ----------

// inkOf 将 style.ColorValue（纯色、函数、信号或备忘录）解包为
// 一个读取函数，因为Mix和其他颜色运算只接受具体颜色。
// 值联合带有类型约束，因此它们仅出现在泛型位置。
func inkOf[C style.ColorValue](v C) func() style.Color {
	if f, ok := any(v).(func() style.Color); ok {
		return f
	}
	if g, ok := any(v).(interface{ Get() style.Color }); ok {
		return g.Get
	}
	col, _ := any(v).(style.Color)
	return func() style.Color { return col }
}

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

// 字形是一个 Lucide 图标大小的 DIP 正方形。
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// card 是各处共用的入场卡片外壳。
func card() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(
		style.Width(style.Fill),
		style.Radius(t.Radius*1.5),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Background(style.Palette.Background),
		style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.Palette.Text.Alpha(0.06)}),
	)
	return kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
}

// “图块”是一个带颜色的方形图标；“点亮”使填充色和文字颜色呈现动画效果。
// // mark 和 ink 接受反应式值，因此调用者可以交换图标
// // 或在不重建的情况下着色。
func tile[M ui.StringValue, C style.ColorValue](mark M, ink C, size float32, lit func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	tint := inkOf(ink)
	readMark := kit.Read(mark)
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(
		style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius),
	)
	box.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return t.SurfaceHover.Mix(tint(), 0.14*unit(lit()))
	}, ui.Snappy).Get))
	box.Style(style.TextColor(ui.AnimateColorTo(func() style.Color {
		return t.TextMuted.Mix(tint(), unit(lit()))
	}, ui.Snappy).Get))
	return box.Children(func() {
		ui.Icon(func() *ui.SVG { return icon.Must(readMark()) }).
			Style(style.Width(size*0.5), style.Height(size*0.5), style.NoShrink(true)).
			ContentTransition(ui.ContentTransition{}).Key(ui.Untrack(readMark))
	})
}

// tileStill 是 tile 的装配期版本：图标、墨色、亮灭都在装配那一眼就定下了，
// 读数里一个信号也没有，套补间只每帧多造一个初值即终值的 Animated。脸色算法与
// tile 的终值同式，两件长得很一样。状态真要跟着宿主走的（automation 的 onSig、
// scene 的 activeSig）仍得走 tile。
func tileStill(mark string, ink style.Color, size float32, lit bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	on := unit(lit)
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(
		style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius),
	)
	box.Style(style.Background(t.SurfaceHover.Mix(ink, 0.14*on)), style.TextColor(t.TextMuted.Mix(ink, on)))
	return box.Children(func() {
		ui.Icon(func() *ui.SVG { return icon.Must(mark) }).
			Style(style.Width(size*0.5), style.Height(size*0.5), style.NoShrink(true)).
			ContentTransition(ui.ContentTransition{})
	})
}

// “仪表”是一个用墨水填充的条形图；“增长”提供一个入口动画。
// share 接受 binding，运行中的倒计时会带动填充移动。
func meter[S ui.FloatValue, C style.ColorValue](share S, ink C) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	bar := ui.Box().Style(
		style.Width(style.Fill), style.Height(t.Space(1.5)),
		style.Radius(999), style.Background(style.Palette.SurfaceHover),
	)
	grow := ui.Keyframes([]ui.Keyframe{
		{At: 0, Value: 0},
		{At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
	})
	// kit.ReadNum 将一个纯数字或绑定解包为一个函数。
	read := kit.ReadNum(share)
	tint := inkOf(ink)
	w := ui.AnimateTo(func() float32 { return max(0, min(1, float32(read()))) }, ui.Smooth)
	col := ui.AnimateColorTo(tint, ui.Snappy)
	return bar.Draw(func(p *ui.Painter, r ui.Rect) {
		// 色彩不循迹；入口与泉水呼唤着它们的画框。
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * grow.Peek() * w.Peek(), H: r.H}, col.Peek(), 999)
	})
}

// unique 在条目空白或重复时 panic。
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("home: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// number groups 当前区域设置的数字。
func number(n any) string {
	c := ui.Current()
	// 格式是窗口的属性，而不是数字的属性：读取一次。
	return i18n.FormatNumber(c.Region().Peek().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
}

// “切换”是一个带有滑动旋钮的带标签开关，位于“响应式开启”之后。
func toggle(label string, on func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(
		style.Width(t.Space(9)), style.Height(t.Space(5)),
		style.NoShrink(true), style.Radius(999),
	))
	b.Checked(on)
	hover := wireHover(b)
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return t.SurfaceHover.Mix(t.Border, 0.6*unit(hover.Get())).Mix(t.Accent, unit(on()))
	}, ui.Snappy).Get))
	knob := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
	pad := t.Space(0.5)
	return b.Draw(func(p *ui.Painter, r ui.Rect) {
		d := r.H - 2*pad
		// 颜料不循迹；旋钮的弹簧自成一格。
		x := pad + knob.Peek()*(r.W-r.H)
		p.Fill(ui.Rect{X: r.X + x, Y: r.Y + pad, W: d, H: d}, style.Palette.Background, d/2)
	})
}

// 圆形是背景中的圆形图标按钮，鼠标悬停时会变亮。
// label 和 mark 接受反应式值，因此播放/暂停按钮可以在原位重新显示文字。
func round[L, M ui.StringValue](label L, mark M, size float32, bg, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	readMark := kit.Read(mark)
	b := kit.Press(ui.ButtonBase().Label(label).Style(
		style.Width(size), style.Height(size),
		style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center),
		style.Radius(999), style.TextColor(ink),
	))
	hover := wireHover(b)
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return bg.Mix(t.Text, 0.08*unit(hover.Get()))
	}, ui.Snappy).Get))
	return b.Children(func() {
		ui.Icon(func() *ui.SVG { return icon.Must(readMark()) }).
			Style(style.Width(size*0.45), style.Height(size*0.45), style.NoShrink(true)).
			ContentTransition(ui.ContentTransition{}).Key(ui.Untrack(readMark))
	})
}

// 圆弧按顺时针方向从 a0 度到 a1 度。
func arc(cx, cy, r, a0, a1 float32) *ui.Path {
	var p ui.Path
	n := max(2, int(math.Abs(float64(a1-a0))/4))
	for i := 0; i <= n; i++ {
		a := float64(a0+(a1-a0)*float32(i)/float32(n)) * math.Pi / 180
		x, y := cx+r*float32(math.Sin(a)), cy-r*float32(math.Cos(a))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return &p
}

// ring 是从顶部顺时针的闭合圆路径。
func ring(cx, cy, r float32) *ui.Path {
	return arc(cx, cy, r, 0, 360).Close()
}

// ---------- countdown ----------

// countdown 返回 signal，保存到 until 的整秒数，每秒唤醒一次。
func countdown(until time.Time) *ui.Signal[int64] {
	c := ui.Current()
	now := c.Now()
	sig := ui.NewSignal(remaining(until, now))
	if sig.Peek() > 0 {
		var tick func()
		tick = func() {
			n := c.Now()
			sig.Set(remaining(until, n))
			if sig.Peek() > 0 {
				c.After(nextSec(until, n), tick)
			}
		}
		c.After(nextSec(until, now), tick)
	}
	return sig
}

// remaining 计算 now 到 until 的整秒，下限为 0。
func remaining(until, now time.Time) int64 {
	secs := until.Unix() - now.Unix()
	if until.Nanosecond() > now.Nanosecond() {
		secs++
	}
	if secs <= 0 {
		return 0
	}
	return secs
}

// nextSec 返回到 until 前下一整秒边界的时长。
func nextSec(until, now time.Time) time.Duration {
	frac := time.Duration((until.Nanosecond()-now.Nanosecond()+1e9)%1e9) * time.Nanosecond
	if frac == 0 {
		frac = time.Second
	}
	return frac + time.Millisecond
}

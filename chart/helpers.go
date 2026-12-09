// Package chart 用 MyGo 的 ui/chart 绘制数据。
package chart

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// tone 返回系列 i 的颜色：主题色，每圈变浅。
func tone(t *ui.Theme, i int) s.Color {
	base := []s.Color{t.Accent, t.Success, t.Warning, t.Danger}
	return base[i%len(base)].Mix(t.Background, 0.35*float32(i/len(base)%3))
}

// growth 是标记样式处读取的入场生长动画。
// 它是跟随的值而非快照：视图只跑一次，
// 要长高的标记从此函数取 span。
func growth() *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
}

// rampOf 供 Draw 用的同款上升：路径是画出来的，
// 无样式订阅，相位跟 Painter 时钟走。
// 与 growth 同为 700ms、同缓动，标记与路径齐长。
func rampOf() func(p *ui.Painter) float32 {
	return kit.Ramp(700*time.Millisecond, ui.EaseOut)
}

// static 在图表生长时保持位置的 span：柱的 band 或热图行。
func static(s mc.Span) func() mc.Span { return func() mc.Span { return s } }

// risen 是柱从刻度零到 value 的 span，经 growth 拉伸。
// 缩放的是值而非比例，域低于零时柱仍从零线起，
// 等同旧版每帧 y.Span(0, v*g)。
func risen(g *ui.Animated, y mc.Linear, value float64) func() mc.Span {
	return grown(g, y, 0, value)
}

// grown 是随 g 从零线量出的 lo..hi span：
// 柱离零线升起，堆叠段与下方段一同抬起。
func grown(g *ui.Animated, y mc.Linear, lo, hi float64) func() mc.Span {
	return func() mc.Span {
		k := float64(g.Get())
		return y.Span(lo*k, hi*k)
	}
}

// reaching 从固定基线朝 value 延伸，长度随 growth：
// 瀑布图的台阶仍落向终点。
func reaching(g *ui.Animated, y mc.Linear, base, value float64) func() mc.Span {
	return func() mc.Span { return y.Span(base, base+(value-base)*float64(g.Get())) }
}

// num 返回固定分数，供只淡入的标记用。
func num(v float32) func() float32 { return func() float32 { return v } }

// stretching 的远端随 g 从近端伸出，用于
// 不从刻度零起画的标记：Gantt 任务从起点伸向终点。
func stretching(g *ui.Animated, s mc.Span) func() mc.Span {
	return func() mc.Span { return mc.Span{Lo: s.Lo, Hi: s.Lo + (s.Hi-s.Lo)*g.Get()} }
}

// growBy 是随 g 变大的尺寸，用于圆点直径。
func growBy(g *ui.Animated, v float32) func() float32 {
	return func() float32 { return v * g.Get() }
}

// spring 让标记补间到新值。
var spring = ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Size: true, Colors: true, Shadow: true})

// springs 把每个值缓动到目标。
//
// 起手值取 Peek：这是造补间时抄下的当前值，不是订阅——装配体里 Get 会被 1.0 记成
// 「读一次就再也不跟」，而跟着目标走的是 AnimateTo 自己挂的那条 Watch。
func springs(_ string, vs []float64) []float64 {
	out := make([]float64, len(vs))
	for i := range vs {
		idx := i
		out[i] = float64(ui.AnimateTo(func() float32 { return float32(vs[idx]) }, ui.Snappy).Peek())
	}
	return out
}

// eased 把绘图分数缓动为标记的布局弹簧。
func eased(_ string, fs []float32) []float32 {
	out := make([]float32, len(fs))
	for i := range fs {
		idx := i
		out[i] = ui.AnimateTo(func() float32 { return fs[idx] }, ui.Snappy).Peek()
	}
	return out
}

// finite 遇到 NaN 或无穷则 panic。
func finite(component, label string, vs ...float64) {
	for _, v := range vs {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			panic(fmt.Sprintf("chart: %s %q values must be finite", component, label))
		}
	}
}

// chosen 检查选中在 -1..n-1。
func chosen(component, label string, at *int, n int) {
	if at == nil || *at < -1 || *at >= n {
		panic(fmt.Sprintf("chart: %s %q needs a choice from -1 to %d", component, label, n-1))
	}
}

// sel 把宿主 *int 选中桥接为 signal：视图只跑一次，
// 选中须动 signal 才能让标记墨色绑定重算；
// Watch 写回宿主指针。轮询让宿主外改选中无需重挂。
func sel(at *int) *ui.Signal[int] {
	sig := ui.NewSignal(*at)
	ui.Watch(sig.Get, func(v, _ int) { *at = v })
	kit.EveryTick(func() {
		if v := *at; v != sig.Peek() {
			sig.Set(v)
		}
	})
	return sig
}

// choose 在点击时选中 i；经 sel 传到各标记绑定，
// root.SetChanged 告诉宿主是用户改的选中（非应用写指针）。
func choose(root ui.Element, picked *ui.Signal[int], i int, component string) {
	picked.Set(i)
	root.SetChanged()
	sound.Play(sound.Select)
	kit.Log(component, "chose", "index", i)
}

// bools 把宿主 *[]bool 桥成 signal，同 sel 对 *int：
// 视图只跑一次，隐藏系列须唤醒读它的绑定。
// equal 让 signal 持切片；轮询捕获宿主静默翻转。
// 组件写回宿主同步完成，无需 Watch 镜像。
func bools(p *[]bool) *ui.Signal[[]bool] {
	// signal 存副本：宿主标志在其数组里，
	// 不复制则原位翻转会与 signal 判等而不唤醒。
	sig := ui.NewSignalFunc(append([]bool(nil), *p...), func(a, b []bool) bool { return slices.Equal(a, b) })
	kit.EveryTick(func() {
		if !slices.Equal(*p, sig.Peek()) {
			sig.Set(append([]bool(nil), *p...))
		}
	})
	return sig
}

// def 给空文案字段填默认值。
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// height 取 h；零则用默认高度。
func height(h float32) float32 {
	c := ui.Current()
	if h < 0 || math.IsNaN(float64(h)) || math.IsInf(float64(h), 0) {
		panic("chart: Height must be finite and not negative")
	}
	if h == 0 {
		return ui.Untrack(c.Theme).Space(56)
	}
	return h
}

// side 取尺寸 v；零则用 fallback。
func side(comp, label string, v, fallback float32) float32 {
	if v < 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		panic(fmt.Sprintf("chart: %s %q sizes must be finite and not negative", comp, label))
	}
	if v == 0 {
		return fallback
	}
	return v
}

// plot 是带标签的绘图区，轴标签用 muted 样式。
func plot(label string, axes mc.Axes, h float32, build func(area ui.Element)) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	axes.Label = func(_ mc.Side, tick mc.Tick) {
		ui.Text(tick.Label).Style(s.NoWrap(true), s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted))
	}
	return mc.Plot(axes, build).Label(label).Style(s.Width(s.Fill)).Style(s.Height(height(h))).Style(s.Gap(t.Space(1.5)))
}

// grid 在每个刻度处画细线。
func grid(t *ui.Theme, ticks []mc.Tick) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) {
		for _, tick := range ticks {
			y := mc.Y(r, tick.At)
			p.Line(r.X, y, r.X+r.W, y, 1, t.Border)
		}
	}
}

// follow 提示悬停点，点击选中。picked 是组件的 sel 桥，
// choose 经 Watch 写入宿主指针；hover 为组件 signal，
// mc.Select 随指针更新。root 为组件返回值，用于 OnChange。
func follow(root ui.Element, area ui.Element, picked *ui.Signal[int], hover *ui.Signal[int], xs []float32, top float32, describe func(i int) string, component string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	mc.Select(area, mc.Selection{
		Index:    hover,
		Xs:       func() []float32 { return xs },
		Describe: describe,
	})
	area.OnClick(func() {
		if i := hover.Peek(); i >= 0 {
			choose(root, picked, i, component)
		}
	})
	ui.Dynamic(func() {
		if i := hover.Get(); i >= 0 {
			mc.RuleX(xs[i], 1).Style(s.Background(s.Palette.TextMuted.Alpha(0.5)))
			mc.Anchor(xs[i], top, s.Center, s.End, func() {
				tip := ui.Text(describe(i)).Style(s.NoWrap(true), s.FontSize(t.Rem(0.75)), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
					Background), s.BorderWidth(1), s.BorderColor(s.Palette.
					Border), s.Margin(0, 0, t.Space(1), 0))
				kit.Arrive(tip, s.Transform{Y: t.Space(1)}, 0)
			})
		}
	})
}

// legend 按系列颜色列出名称。
func legend(names []string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(s.Wrap(true), s.Gap(t.Space(3))).Children(func() {
		for i, n := range names {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.Radius(999), s.Background(tone(t, i)))
				kit.Muted(n).Style(s.NoWrap(true), s.FontSize(t.Rem(0.8)))
			}).Key(i)
		}
	})
}

// named 检查名称非空且不重复。
func named(component, label string, names []string) {
	if label == "" || len(names) == 0 {
		panic(fmt.Sprintf("chart: %s needs a label and names", component))
	}
	seen := map[string]bool{}
	for _, n := range names {
		if n == "" || seen[n] {
			panic(fmt.Sprintf("chart: %s %q names need text and no twins", component, label))
		}
		seen[n] = true
	}
}

// minTime 返回 a、b 中较早者。
func minTime(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

// maxTime 返回 a、b 中较晚者。
func maxTime(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

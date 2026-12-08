// Package health holds health and fitness components.
package health

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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

// wireHover tracks pointer hover for animated styles.
//
// 1.0 的视图只装配一轮，旧的「每帧问一次 b.Hovered()」没有了：悬停只能由 OnHover
// 写进信号，再让 s.Background(ui.AnimateColorTo(func() … { hot.Get() … }).Get) 去读，
// 底色才会在指针进来进来出去时补间。纯换色不必绕这一层，直接 s.Hover(常量属性)。
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}

// ptrBool mirrors host *bool in a signal so bound widgets stay reactive.
//
// 组件内部一律读写信号：1.0 装配一轮，直接改 *bool 既不会让界面重画，也不会让
// 「跑完了没」这类判断跟着变。信号是这些件唯一的事实来源，Watch 只负责把它抄回宿主。
func ptrBool(ptr *bool) *ui.Signal[bool] {
	if ptr == nil {
		panic("health: nil bool state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ bool) { *ptr = v })
	return sig
}

// ptrInt mirrors host *int in a signal.
func ptrInt(ptr *int) *ui.Signal[int] {
	if ptr == nil {
		panic("health: nil int state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ int) { *ptr = v })
	return sig
}

// ptrFloat64 mirrors host *float64 in a signal.
func ptrFloat64(ptr *float64) *ui.Signal[float64] {
	if ptr == nil {
		panic("health: nil float64 state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ float64) { *ptr = v })
	return sig
}

// listGen drives ui.DynamicOn so mutable slices can rebuild rows.
//
// 切片不能当信号的值类型（NewSignal 要 comparable），而水杯、习惯格、剂量表这些
// 宿主持有的是 *[]T 与 *[][]bool：改一次内容就得整段重建，用一个自增的代号当引子。
func listGen() *ui.Signal[int] { return ui.NewSignal(0) }

func bumpList(gen *ui.Signal[int]) { gen.Set(gen.Get() + 1) }

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// card is the shared arriving card surface.
//
// 底色、边框、阴影都是从主题读出来的常量，装配时定死没有代价：迁移工具按「样式在装配时
// 算好」报警，这里正是那种不需要绑定的情形（同 kit.Card）。
func card() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius*1.5), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Background), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.Palette.
		Text.Alpha(0.06)}))
	return kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
}

// tile is a tinted icon square.
//
// ink 收 style.ColorValue 而不是 Color：剂量表那块药丸在标记后要跟着变暗，常量色绑不住
// （视图只装配一轮）。其余调用点照样传 style.Color，泛型自己收成取值函数。
func tile[V style.ColorValue](mark string, ink V, size float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	read := readInk(ink)
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(func() style.Color { return read().Alpha(0.12) }), style.TextColor(read))
	return box.Children(func() { glyph(mark, size*0.5) })
}

// meter is a bar filled to share in ink.
//
// share 与 ink 收值并集而不是 float32/style.Color：常量传法与旧写法一样，而像
// Intervals 那种每秒递减的水位要传取值函数，补间才有东西可跟（视图只装配一轮，
// 绑不住的值就停在装配那一刻）。
func meter[V ui.FloatValue, C style.ColorValue](share V, ink C) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	read := kit.ReadNum(share)
	fill := readInk(ink)
	bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(1.5)), style.Radius(999), style.Background(style.Palette.SurfaceHover))
	// 入场是一次性的 0→1（关键帧做完就停在末值），水位是跟着取值动的补间：
	// 旧的 bar.Keyframes("grow") 挂在元素上，1.0 改成在组件体里做一次，绘制里读。
	grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	level := ui.AnimateTo(func() float32 { return float32(max(0, min(1, read()))) }, ui.Smooth)
	col := ui.AnimateColorTo(fill, ui.Snappy)
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * grow.Peek() * level.Peek(), H: r.H}, col.Peek(), 999)
	}))
	// Draw 不跟踪信号：动画值在绘制回调里读到的是这一帧的值，元素却不知道它们动了。
	// Effect 读一次并索要重绘；动画跑完值不再变，重绘也就停，不会白要帧。
	ui.Effect(func() { grow.Get(); level.Get(); col.Get(); bar.Repaint() })
	return bar
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("health: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// numbers returns a formatter grouping integers for the current locale.
//
// 区域只在建件时读一次：绑定会在 Signal.Set 的那一刻同步补算，测试里那一下不在窗口
// 里，ui.Current() 会直接 panic。typography 的 formatLocale 是同一个口径——数字跟着
// 信号滚，区域跟着系统走，不必让绑定去盯它。
func numbers() func(any) string {
	c := ui.Current()
	// Region 在 1.0 是 Reader：区域是异步定的，取当前值用 Peek，不在建件时留跟踪。
	locale := c.Region().Peek().FormatLocale(c.Locale())
	return func(n any) string {
		return i18n.FormatNumber(locale, n, i18n.NumberOptions{Integer: true})
	}
}

// ring is a circle path starting at the top, clockwise.
func ring(cx, cy, r float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-r)
	p.CubeTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy)
	p.CubeTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r)
	p.CubeTo(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy)
	p.CubeTo(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r)
	return p.Close()
}

// dial is a ring track with an arc to share.
func dial[V ui.FloatValue, C style.ColorValue](size float32, share V, ink C, inside func()) ui.Element {
	read := kit.ReadNum(share)
	fill := readInk(ink)
	d := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
	grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	arc := ui.AnimateTo(func() float32 { return float32(max(0, min(1, read()))) }, ui.Smooth)
	col := ui.AnimateColorTo(fill, ui.Snappy)
	d.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		w := size * 0.1
		cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
		p.StrokePath(ring(cx, cy, rr), w, style.Palette.SurfaceHover)
		if a := grow.Peek() * arc.Peek(); a > 0 {
			p.StrokePath(ring(cx, cy, rr).Trim(0, a), w, col.Peek())
		}
	}))
	// 同 meter：绘制不跟踪，动画在走的时候由 Effect 索要重绘。
	ui.Effect(func() { grow.Get(); arc.Get(); col.Get(); d.Repaint() })
	return d.Children(inside)
}

// trend draws values from lo to hi as a line.
func trend(values []float64, lo, hi float64, ink style.Color, height float32, guide float64) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	box := ui.Box().Style(style.Width(style.Fill), style.Height(height))
	// 描线进度是一次性入场，跑完就停在满值；墨色是常量参数，装配时定死，
	// 不再需要旧 AnimateColor 那种「同一个元素换色」的补间。
	draw := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 800 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	out := box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		k := draw.Peek()
		pad := t.Space(1)
		y := func(v float64) float32 { return r.Y + pad + (r.H-2*pad)*float32((hi-v)/(hi-lo)) }
		x := func(i int) float32 { return r.X + pad + (r.W-2*pad)*float32(i)/float32(len(values)-1) }
		if guide >= lo && guide <= hi {
			gy := y(guide)
			for gx := r.X; gx < r.X+r.W; gx += t.Space(2) {
				p.Line(gx, gy, min(gx+t.Space(1), r.X+r.W), gy, 1, style.Palette.TextMuted.Alpha(0.6))
			}
		}
		var line, area ui.Path
		line.MoveTo(x(0), y(values[0]))
		area.MoveTo(x(0), r.Y+r.H).LineTo(x(0), y(values[0]))
		for i := 1; i < len(values); i++ {
			line.LineTo(x(i), y(values[i]))
			area.LineTo(x(i), y(values[i]))
		}
		area.LineTo(x(len(values)-1), r.Y+r.H)
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * k, H: r.H}, 0, func() { p.FillPath(area.Close(), ink.Alpha(0.12)) })
		p.StrokePath(line.Trim(0, k), t.Space(0.5), ink)
		p.FillPath(ring(x(len(values)-1), y(values[len(values)-1]), t.Space(1)*k), ink)
	}))
	ui.Effect(func() { draw.Get(); out.Repaint() })
	return out
}

// secondsLeft is whole seconds left at now, a partial second rounded up.
//
// 旧的 countdown 顺手 c.After 一帧，让 0.11 的即时循环过一秒再跑一遍；1.0 的视图只
// 装配一轮，「再要一帧」不会让文本重算，所以这里收成一个纯函数：读钟的活交回调用方，
// Intervals 用 ui.OnFrame 推进一条信号，绑在文本上的取值函数再跟着走。
func secondsLeft(until, now time.Time) int64 {
	// Unix seconds: Sub saturates past 292 years.
	secs := until.Unix() - now.Unix()
	if until.Nanosecond() > now.Nanosecond() {
		secs++
	}
	if secs < 0 {
		return 0
	}
	return secs
}

// clock formats seconds as m:ss, or h:mm:ss past an hour.
func clock(secs int64) string {
	if secs >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", secs/3600, secs/60%60, secs%60)
	}
	return fmt.Sprintf("%d:%02d", secs/60, secs%60)
}

// readInk collapses a style.ColorValue into a getter, as kit.Read does for text.
//
// Draw 回调与 ui.AnimateColorTo 要的都是「现在是什么色」，而 style.ColorValue 只是个
// 并集约束，不能当参数类型用，所以先收成取值函数再交给动画。落在最后一条是约束允许的
// 形式却没人这么传（Color 是结构体，没有 ~），给个透明色而不是 panic。
func readInk[V style.ColorValue](v V) func() style.Color {
	switch x := any(v).(type) {
	case style.Color:
		return func() style.Color { return x }
	case func() style.Color:
		return x
	case *ui.Signal[style.Color]:
		return x.Get
	case *ui.Memo[style.Color]:
		return x.Get
	}
	return func() style.Color { return style.Transparent }
}

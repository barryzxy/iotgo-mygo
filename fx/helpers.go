package fx

import (
	"math"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// 场景是内容所在的裁剪背景。
func scene(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("fx: a backdrop needs content")
	}
	t := ui.Untrack(c.Theme)
	return ui.Box().Style(style.Width(style.Fill), style.MinHeight(t.Space(40)), style.Radius(t.Radius), style.Overflow(style.Clip))
}

// // mounted 标记了组件构建所在的帧。组件主体运行
// // 在 1.0 中为一次，因此这是挂载而不是读取值
// // 每个帧，这就是 0.11.1 的关键帧循环的含义：一个绘图从
// // 出现的帧，因此录制的剪辑将从循环开始处打开
// //而不是墙上时钟碰巧所在的位置。
func mounted() time.Time { return ui.Current().Now() }

// // phase 是循环在当前帧中的位置，范围为 0 到 1
// // 绘制，用于随时间移动的图形。0.11.1 保持循环开启
// // 该元素并返回此帧的值，因此效果可以在需要时
// // 保持不变；1.0 版使用 p.Now 和 p.AnimationFrame（docs/ui/motion.md）来控制绘制速度，
// // 还会将滚动出视野的背景停靠起来，而不是请求帧。
// // 减少的运动停在 0：调用者比较相位，因此停在 1
// // 因为动画循环会使它们翻转。
func phase(p *ui.Painter, start time.Time, period time.Duration) float32 {
	if p.ReduceMotion() {
		return 0
	}
	p.AnimationFrame()
	return float32(p.Now().Sub(start)%period) / float32(period)
}

// // 只要组件在每个周期内旋转 0 到 1 次
// // 鞋楦，适用于无法通过绘制来确定步速的情况：这是款式所需要的一个数值，
// // 例如渐变的角度。使用 s.Dynamic 或
// // 属性被赋予一个函数，因此绑定在每一帧上运行，而不是
// // component.ui.Loop 保持为 1，而桌面要求减少动画效果，这
// // 因为转弯坡度落在与 0 相同的站点上。
func spin(period time.Duration) *ui.Animated { return ui.Loop(period, ui.Linear) }

// rnd 是 i 和 salt 的固定伪随机分数。
func rnd(i int, salt uint32) float32 {
	s := uint32(i)*747796405 + 2891336453 + salt*2654435761
	w := ((s >> ((s >> 28) + 4)) ^ s) * 277803737
	return float32((w>>22)^w) / float32(math.MaxUint32+1.0)
}

// fract 是 v 的小数部分。
func fract(v float32) float32 { return v - float32(math.Floor(float64(v))) }

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// 调色板是主题的四种信号色。
func palette(t *ui.Theme) []style.Color {
	return []style.Color{t.Accent, t.Success, t.Warning, t.Danger}
}

// at 是 col 在 place 的渐变点。
func at(col style.Color, place float32) ui.GradientStop {
	return ui.GradientStop{Color: col, At: place}
}

// 线段笔画在任意角度画出一条直线。
func segment(p *ui.Painter, x0, y0, x1, y1, width float32, col style.Color) {
	var l ui.Path
	p.StrokePath(l.MoveTo(x0, y0).LineTo(x1, y1), width, col)
}

// 光晕勾勒出一个柔和的圆盘，从中心向外逐渐消散。
func glow(p *ui.Painter, x, y, radius float32, col style.Color, alpha float32) {
	const rings = 12
	for i := range rings {
		var disc ui.Path
		p.FillPath(disc.Circle(x, y, radius*(1-float32(i)/rings)), col.Alpha(alpha/rings))
	}
}

// // pointer 是以下内容所保留的：指针在方框中的位置，已缓动，
// // 以及悬停淡入的程度。
type pointer struct {
	x, y, a *ui.Animated
	over    *ui.Signal[bool]
}

// 跟随指针平滑移动，并在悬停时淡出。1.0 没有 PointerPosition 可供查询
// 每个帧：OnPointerMove 报告指针在元素框中的位置，以及 OnHover
// // 当它离开时，每个元素都会写入一个信号，动画值会随之变化
// // 它。Draw 通过 move 读取它们，move 会窥视 — 一次被跟踪的读取
// // 没有订阅绑定 — 并请求下一帧
// // 而光线仍在移动。
func follow(root ui.Element) pointer {
	pos := ui.NewSignal(ui.Point{})
	over := ui.NewSignal(false)
	p := pointer{
		x:    ui.AnimateTo(func() float32 { return pos.Get().X }, ui.Smooth),
		y:    ui.AnimateTo(func() float32 { return pos.Get().Y }, ui.Smooth),
		a:    ui.AnimateTo(func() float32 { return unit(over.Get()) }, ui.Smooth),
		over: over,
	}
	root.OnPointerMove(func(x, y float32) {
		pos.Set(ui.Point{X: x, Y: y})
		if !over.Peek() {
			p.x.Jump(x)
			p.y.Jump(y)
		}
		over.Set(true)
	})
	// 进入时，光线会直接聚焦到指针上，而不是从原位置漂移过去
	// 左侧，这就是 0.11.1 的“刚刚进入”测试在每次跳转前所做的操作。
	root.OnHover(func(in bool) {
		if in {
			p.x.Jump(pos.Peek().X)
			p.y.Jump(pos.Peek().Y)
			over.Set(true)
			return
		}
		over.Set(false)
	})
	return p
}

// // move 是光线在正在绘制的帧中的位置。它询问
// // 在指针仍位于元素上方时用于下一帧，或
// // 尚无确定的值，因为此处没有任何绑定：绘图是
// // 促成帧生成的原因（docs/ui/motion.md）。
func (p pointer) move(pt *ui.Painter) (x, y, a float32) {
	x, y, a = p.x.Peek(), p.y.Peek(), p.a.Peek()
	if p.over.Peek() || !p.x.Settled() || !p.y.Settled() || !p.a.Settled() {
		pt.AnimationFrame()
	}
	return
}

// // burst 返回一个从 0 到 1 的读数，每次都会重新开始
// // run 继续执行，然后调用 fire。在...之前，它停留在 1。
// // 第一次更改，0.11.1 版本也是这样写的：突发是……
// // 呼叫者通过碰撞运行请求，而不是第一个遇到的东西
// // 帧，而 1 是每个调用者已经读作“没有剩余的
// // draw".
//
// // 突发不需要动画值：它是从某个时刻开始的时间，
// //因此，该时刻进入一个信号，读数从中减去它
// // 帧自己的时间，在帧仍在运行时请求下一帧
// // 在空中 (docs/ui/motion.md)。一旦结束，它就会停止询问。fire carries
// // 声音和日志属于同一个节拍，因此它们
// // 无需自己的 Watch，也无需跳过 Watch 的首次应用
// // — 现在运行的是这个，prev 作为零值，无论
// // 从未运行过，从未移动过。
func burst(run *ui.Signal[uint64], d time.Duration, fire func(v uint64)) func(p *ui.Painter) float32 {
	c := ui.Current()
	at := ui.NewSignal[time.Time](time.Time{})
	ui.Watch(run.Get, func(v, prev uint64) {
		if v == prev {
			return
		}
		at.Set(c.Now())
		if fire != nil {
			fire(v)
		}
	})
	return func(p *ui.Painter) float32 {
		start := at.Peek()
		if start.IsZero() || p.ReduceMotion() {
			return 1
		}
		k := float32(p.Now().Sub(start)) / float32(d)
		if k >= 1 {
			return 1
		}
		p.AnimationFrame()
		return k
	}
}

// “点击”是“单击”在方框中的位置，以及何时单击。
type tap struct {
	x, y float32
	at   time.Time
}

// // 每次在根元素上点击都会触发点击提示，永久保留。1.0 不提供位置信息。
// // 在点击旁边进行轮询，因此按下通过 OnPointer 传递，其中包含
// //在它落下的方框中：键盘的咔哒声不会让颜料迸溅，
// // 这是对跟随指针的效果的如实解读。
// // list 是一个切片的信号，因此是 NewSignalFunc；处理程序写入它，并且
// // 重新绘制。返回的是在正在绘制的帧中进行的读取，
// // 与突发一样：它会丢弃已过期的内容，并请求
// // 在还有任何内容需要淡出时进入下一帧，因此绘制过程会自行调整速度
// //并在最后一次轻触结束后停止。
func taps(root ui.Element, name string, cue sound.Cue, life time.Duration) func(p *ui.Painter) []tap {
	c := ui.Current()
	list := ui.NewSignalFunc[[]tap](nil, nil)
	press := ui.NewSignal(ui.Point{X: -1, Y: -1})
	record := func(x, y float32) {
		if c.Preferences().ReduceMotion {
			return
		}
		now := c.Now()
		keep := fading(list.Peek(), now, life)
		next := append(slices.Clone(keep), tap{x: x, y: y, at: now})
		list.Set(next)
		sound.Play(cue)
		kit.Log(name, "tap", "count", len(next))
		root.Repaint()
	}
	root.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			press.Set(ui.Point{X: ev.X, Y: ev.Y})
		}
	})
	root.OnClick(func() {
		pt := press.Peek()
		if pt.X < 0 {
			b := root.LayoutBounds()
			pt = ui.Point{X: b.W / 2, Y: b.H / 2}
		}
		record(pt.X, pt.Y)
	})
	return func(p *ui.Painter) []tap {
		keep := fading(list.Peek(), p.Now(), life)
		if len(keep) > 0 {
			p.AnimationFrame()
		}
		return keep
	}
}

// // 淡出操作会从按时间顺序排列的列表中删除比生命周期更早的条目
// // 顺序。列表会随着事情的发生而不断添加，所以
// // “is still alive”是一个后缀：它在帧中不占用空间。
// // Trail 的标记形状相同，因此它们共享类型。
func fading(list []tap, now time.Time, life time.Duration) []tap {
	i := slices.IndexFunc(list, func(v tap) bool { return now.Sub(v.at) < life })
	if i < 0 {
		return nil
	}
	return list[i:]
}

// 颜料从A流到B；按住Shift键可停止流动波纹。
var paint = shader.MustCompile(`package main

var A vec4
var B vec4
var Shift float
var Flow float

func Fragment(dst vec4, pos vec2) vec4 {
	x := pos.x / rectSize().x
	f := mix(x, 0.5+0.5*sin(6.2832*(x-Shift)), Flow)
	c := mix(A, B, f)
	return vec4(c.rgb*c.a, c.a)
}
`)

// 标题是粗体跨度，文本填充的绘图。
func headline(text string) ui.Span {
	c := ui.Current()
	if text == "" {
		panic("fx: text effects need text")
	}
	return ui.Span{Text: text, Style: style.Of(style.FontSize(ui.Untrack(c.Theme).Rem(1.5)), style.FontWeight(700))}
}

// filled是一个带标签的框，大小为s。1.0测量Painter之外的跨度，使用
// ui.ShapeRichText，它将它们布局为 RichText；然后着色器填充
// 有一个与文本大小相同的框可供绘制。
func filled(s ui.Span) ui.Element {
	l := ui.ShapeRichText([]ui.Span{s}, style.Of(), 0)
	return ui.Box().Style(style.Width(l.Width), style.Height(l.Height)).Style(style.NoShrink(true)).Role(ui.RoleText).Label(s.Text)
}

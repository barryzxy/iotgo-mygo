// Package kit holds helpers three or more components share.
package kit

import (
	"log/slog"
	"reflect"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// poseAnim 是「跟着状态变的形变」共用的过渡：Transition 没点名字段时，凡是要绘制的
// 属性（颜色、圆角、阴影、姿态）都动，所以只写 Animation 就够按下缩放、悬停浮起用。
var poseAnim = &ui.Transition{Animation: ui.Snappy, Pose: true}

// Press shrinks e while it is pressed.
//
// 1.0 里悬停与按下是属性的状态而不是每帧的询问：s.Pressed 里的属性只在元素被按住时
// 生效，界面自己更新，不再需要装配一轮去读 e.Pressed()。
func Press(e ui.Element) ui.Element {
	return e.Style(style.Pressed(style.Scale(0.97)), ui.Animate(poseAnim))
}

// Lift raises e 2 DIP while it is hovered.
func Lift(e ui.Element) ui.Element {
	return e.Style(style.Hover(style.Y(-2)), ui.Animate(poseAnim))
}

// // Arrive eases from a pose to rest as the element appears, fading in
// // on the way.
//
// 旧实现每帧读一条关键帧动画的当前值再算位移与透明度；1.0 的 s.Enter 就是「它从
// 哪儿来」，由 ui.Animate 补间到元素本来的样子，所以一段关键帧被一个 Enter 属性替掉。
// 原生把 Fade 从 style.Transform 里摘了，但全库的调用点无一例外传的是 Fade 1（从全透明
// 到场），所以淡入分量收回到这里来做：Enter 里补上首发透明度，过渡再点名 Opacity。
// 调用方若只要位移不要淡入，用 ArriveFade 把淡入量调到 0。
//
// 什么时候真的会播：s.Enter 只在父元素上一帧已经布局过时才放（docs ui/transitions.md），
// 所以整屏第一次装配时大家直接落在静止位——这正是 1.0 想要的，不再满屏乱舞。列表新增行、
// ui.Show 换出来的内容、浮层打开才入场。测试要看到入场，得让件「出现」而不是建好就在场。
func Arrive(e ui.Element, from style.Transform, delay time.Duration) ui.Element {
	return ArriveFade(e, from, 1, delay)
}

// ArriveFade is Arrive with a partial fade: the element starts at 1-fade opaque.
//
// 只有两处旧代码传的不是满淡入（宝箱 0.3、社交动作 0.5），留这个口子给它们，免得为了
// 两个调用点把 Arrive 的首发透明度做成人人要填的参数。
func ArriveFade(e ui.Element, from style.Transform, fade float32, delay time.Duration) ui.Element {
	scale := from.Scale
	if scale == 0 {
		scale = 1
	}
	return e.Style(
		style.Enter(style.Translate(from.X, from.Y), style.Scale(scale), style.Opacity(1-fade)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut, Delay: delay},
			Pose:      true,
			Opacity:   true,
		}),
	)
}

var popSpring = ui.Bouncy

// Enter 与 Pop 是一组「进出的样子」：1.0 里过渡不再是元素的 Transition(...) 方法，
// 而是三个属性叠出来的——s.Enter 说它从哪儿来，s.Exit 说它往哪儿去，ui.Animate 说这段
// 路怎么走。合成一个 style.Of 打包给调用方，用法仍是 el.Style(kit.Enter)。
var (
	// Enter fades an element in from 4 DIP below.
	Enter = style.Of(
		style.Enter(style.Translate(0, 4), style.Opacity(0)),
		style.Exit(style.Translate(0, 4), style.Opacity(0)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 160 * time.Millisecond},
			Opacity:   true,
			Pose:      true,
		}),
	)
	// Pop scales an element in and out with a bounce.
	Pop = style.Of(
		style.Enter(style.Scale(0.9)),
		style.Exit(style.Scale(0.9)),
		ui.Animate(&ui.Transition{Animation: popSpring, Pose: true}),
	)
)

// Click plays cue and runs fn when e is clicked.
//
// 1.0 不再每帧问「它被点过吗」：视图只装配一次，点击只能以回调交付，所以旧的
// `if kit.Clicked(b, cue) {…}` 一律改成 `kit.Click(b, cue, func(){…})`。
func Click(e ui.Element, cue sound.Cue, fn func()) ui.Element {
	return e.OnClick(func() {
		sound.Play(cue)
		if fn != nil {
			fn()
		}
	})
}

// Change plays cue and runs fn when e's value changed.
func Change(e ui.Element, cue sound.Cue, fn func()) ui.Element {
	return e.OnChange(func() {
		sound.Play(cue)
		if fn != nil {
			fn()
		}
	})
}

// WhenMoved runs fn when get's value really moved, and stays silent on the pass
// that assembled the component. was is the value the last pass read, not the
// zero value.
//
// ui.Watch 自己不能替这里做判断：文档写明「The first apply's prev is the zero
// value」，它既在装配那一趟就跑一次，又把起始值当成「从空处变来」。视图只装配一轮
// 时这没差别，可宿主一旦重装配（一次点击推一格 rev、连着端口时每半秒一轮），每个
// Watch 都重新登记一遍，本来就开着的那声 open、没人碰过的那声 tick 于是跟着重响，
// 听着像界面在自己点自己。所以凡是「值动了才响/才记一笔」的地方都比上一趟，而不比
// 零值。起手那一份走 Untrack 取快照：装配体里直接读宿主的信号会被 1.0 记成读一次就
// 不再跟，真正跟着值走的是下面那条 Watch。
func WhenMoved[V comparable](get func() V, fn func(v, was V)) {
	last := ui.Untrack(get)
	ui.Watch(get, func(v, _ V) {
		if v == last {
			return
		}
		was := last
		last = v
		fn(v, was)
	})
}

// EveryTick runs fn now and about every 16 ms until the component unmounts.
//
// 给「宿主写了 *T 却不通知」的兼容桥用：视图只装配一轮，外写指针要有人定期 Peek。
// 新代码应优先信号；必须轮询时走这里，并 OnCleanup 停掉，避免每装一次就多一条链。
func EveryTick(fn func()) {
	c := ui.Current()
	var cancel func()
	var tick func()
	tick = func() {
		fn()
		cancel = c.After(16*time.Millisecond, tick)
	}
	cancel = c.After(0, tick)
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
}

// Card returns the shared card surface.
//
// 只给表面，不给内衬：满幅内容的卡（代码块、文件卡、商品卡）故意贴着边框排布，
// 在这里装默认 Padding 会把它们撑开。要留白由调用方取档位
// theme.InsetCard.Pad()，这样同一个角色在各包里仍是一个数。
func Card() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 阴影是常量（黑 6% 的投影），不随任何状态变，所以它做成一次性属性没有代价：
	// 迁移工具按「样式在装配时算好」报警，这里正是那种不需要绑定的情形。
	return ui.Column().Style(style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Radius(t.Radius), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: Shade(0.06)}))
}

// Settle asks for another paint when e's laid-out read differs from used.
//
// 1.0 没有 c.Invalidate：视图不重跑，能要的只是「再画一帧」。这里改成绘制时比对、
// 不同就 RepaintNext，与旧写法一样是补偿装配那一轮量不到最终盒子的缺口。
// used 是调用方那块数组本身（切片头复制，底层数组共用），发现不同就写回去：
// 光比不写的话，窗口一 resize 就每帧都「不一样」，补帧请求再也不会停。
// 那时这个助手就可以删掉。
func Settle(e ui.Element, used []float32, read func() []float32) {
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		now := read()
		// 装配那一轮 LayoutBounds 还是 0，绘制阶段才量得到最终盒子。
		if len(now) > 0 && now[0] == 0 && r.W > 0 {
			now = []float32{r.W}
		}
		if !slices.Equal(now, used) {
			copy(used, now)
			p.RepaintNext()
		}
	})
}

// Resting reports e still and no longer moving.
//
// 旧实现还会问「正被拖着吗」；1.0 里拖拽不是过渡，元素自己只答得出「还在补间吗」。
// 要连手上那段一起判掉，调用点自己拿 DraggableOptions.Dragging 那条信号（OnDragging
// 是拖放源的回调，不是指针拖拽）。
func Resting(e ui.Element) bool {
	return !e.Transitioning().Peek()
}

// Slide keys content, sliding in toward the side moved to.
//
// 1.0 的视图只装配一轮，「换页」只能由反应式的 key 触发，所以 key 收 IntValue：
// 传 int 与旧写法一样（这一页就此定死，要翻页得自己换信号进来），传
// `*ui.Signal[int]`、`func() int` 或 memo 才会真的滑。方向读在重挂的那一刻，
// 这样切换书写方向后的第一次翻页就用新方向。
func Slide[V IntValue](key V, content func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	box := ui.Box().Style(style.Overflow(style.Clip))
	shift := t.Space(8)
	read := ReadInt(key)
	// 「往哪边滑」要拿这一页和上一页比，而比的对象得跨帧记住：0.11 放在 ui.Local 里，
	// 1.0 就收在闭包的这个变量上（每次装配只有一个 Slide，闭包即身份）。首帧没有上一页，
	// 按前进算。这一份是起手的快照，取它走 Untrack：key 是宿主的信号，装配体里直接读
	// 会被 1.0 记成「读一次就再也不跟」，而真正跟着 key 的是下面那条 DynamicOn。
	prev := ui.Untrack(read)
	box.Children(func() {
		ui.DynamicOn(read, func(k int) {
			d := shift
			if ui.Untrack(ui.Current().Direction) == ui.RightToLeft {
				d = -d
			}
			if k < prev {
				d = -d
			}
			prev = k
			ui.Column().Key(k).Style(
				style.Enter(style.X(d)),
				style.Exit(style.X(-d)),
				ui.Animate(&ui.Transition{Animation: popSpring, Pose: true}),
			).Children(content)
		})
	})
}

// Inside clips fn to its box rounded by radius.
func Inside(radius float32, fn func(p *ui.Painter, r ui.Rect)) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) { p.Clip(r, min(radius, r.W/2, r.H/2), func() { fn(p, r) }) }
}

// Ramp returns a one-shot entrance progress for a Draw callback: 0 at build, 1
// once d has elapsed, eased by ease along the way.
//
// 0.11 是即时模式，视图每帧重跑，元素上的 root.Keyframes 能在绘制回调里直接读到当前值；
// 1.0 的组件体只跑一次，动画值要么绑到属性上（s.Opacity、s.ScaleY 都收 func() float32），
// 要么由绘制自己按时间推进。入场这种「跑完就停」的一次性相位走时间基最省：不建动画值、
// 不占绑定，跑满后连帧都不再索要。减少动效时直接给末值 1，与关键帧「结束在最后的值」同源。
func Ramp(d time.Duration, ease ui.Easing) func(p *ui.Painter) float32 {
	start := ui.Current().Now()
	return func(p *ui.Painter) float32 {
		if p.ReduceMotion() {
			return 1
		}
		k := float32(p.Now().Sub(start)) / float32(d)
		if k >= 1 {
			return 1
		}
		p.AnimationFrame()
		if ease != nil {
			return ease(k)
		}
		return k
	}
}

// // Cycle returns a looping phase for a Draw callback: 0 to 1 every
// // period, 0 under reduced motion.
//
// 与 Ramp 同一个理由，只是不停。减少动效时停在 0 而不是当前相位，画面就此静止；调用方
// 若要「停在某个好看的位置」，自己拿 0 去算即可。
func Cycle(period time.Duration) func(p *ui.Painter) float32 {
	start := ui.Current().Now()
	return func(p *ui.Painter) float32 {
		if p.ReduceMotion() {
			return 0
		}
		p.AnimationFrame()
		return float32(p.Now().Sub(start)%period) / float32(period)
	}
}

// Shade is black at alpha a, for shadows.
func Shade(a float32) style.Color { return style.RGBA(0, 0, 0, a) }

// Read collapses any ui.StringValue into a getter, for the cases where the text
// has to be transformed before it is drawn.
//
// 1.0 的文本属性收 ui.StringValue，但那是个纯并集约束：它不能当参数类型，也不能在
// 函数里对参数做类型断言，所以「大写化的标签」「格式化后的数字」这类要先转一道的手
// 段没有现成写法。这里把它收成取值函数——断言要过 any(v)，因为 V 在实例化时才是具体
// 类型。转好的 func() string 再交给 ui.Text，绑定照旧跟着信号走。
// 能直接把值传给 ui.Text 的场合别绕这里，那条路是 ui 自己实现的。
func Read[V ui.StringValue](v V) func() string {
	switch x := any(v).(type) {
	case string:
		return func() string { return x }
	case func() string:
		return x
	case *ui.Signal[string]:
		return x.Get
	case *ui.Memo[string]:
		return x.Get
	case *ui.Async[string]:
		return x.Get
	}
	// ~string 允许命名字面类型（type Code string），它不命中上面的 case，按底层类型读。
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.String {
		s := rv.String()
		return func() string { return s }
	}
	return func() string { return "" }
}

// ReadNum collapses any ui.FloatValue into a getter, as Read does for strings.
//
// 数值件（Number、Percent、Bytes 这些）要先格式化再交给 ui.Text，所以和 Read 一样得
// 把来源收成取值函数。ui 自己也有 bindFloat，但它把值直接喂给属性 setter，读不到
// 「当前值」这一步，套不进 i18n 的格式化。
func ReadNum[V ui.FloatValue](v V) func() float64 {
	switch x := any(v).(type) {
	case float64:
		return func() float64 { return x }
	case float32:
		f := float64(x)
		return func() float64 { return f }
	case int:
		f := float64(x)
		return func() float64 { return f }
	case func() float64:
		return x
	case *ui.Signal[float64]:
		return x.Get
	case *ui.Memo[float64]:
		return x.Get
	case *ui.Async[float64]:
		return x.Get
	}
	// ~float32、~float64、~int 都可能是命名字面类型，按底层 kind 读。
	switch rv := reflect.ValueOf(v); rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		f := float64(rv.Int())
		return func() float64 { return f }
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		f := float64(rv.Uint())
		return func() float64 { return f }
	case reflect.Float32, reflect.Float64:
		f := rv.Float()
		return func() float64 { return f }
	}
	return func() float64 { return 0 }
}

// CountValue is what a whole-count property takes. ui.FloatValue 的并集里只有 ~int，
// 没有 int64——而字节数、条数这些天生就是 int64，所以按同样的形状补一条。
type CountValue interface {
	~int64 | func() int64 | *ui.Signal[int64] | *ui.Memo[int64]
}

// ReadCount collapses a CountValue into a getter, as Read does for strings.
func ReadCount[V CountValue](v V) func() int64 {
	switch x := any(v).(type) {
	case int64:
		return func() int64 { return x }
	case func() int64:
		return x
	case *ui.Signal[int64]:
		return x.Get
	case *ui.Memo[int64]:
		return x.Get
	}
	switch rv := reflect.ValueOf(v); rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n := rv.Int()
		return func() int64 { return n }
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n := int64(rv.Uint())
		return func() int64 { return n }
	}
	return func() int64 { return 0 }
}

// IntValue is what a paging index takes：Slide 要的是「序号」，而 ui.FloatValue 收的是
// 连续量（~int 不含 int64，也当不了参数约束），所以给它单独一条并集。
type IntValue interface {
	~int | func() int | *ui.Signal[int] | *ui.Memo[int]
}

// ReadInt collapses an IntValue into a getter, as Read does for strings.
func ReadInt[V IntValue](v V) func() int {
	switch x := any(v).(type) {
	case int:
		return func() int { return x }
	case func() int:
		return x
	case *ui.Signal[int]:
		return x.Get
	case *ui.Memo[int]:
		return x.Get
	}
	return func() int { return 0 }
}

// SpanValue is what a duration property takes，形状同 CountValue：ui 没有给时间做并集约束。
type SpanValue interface {
	time.Duration | func() time.Duration | *ui.Signal[time.Duration] | *ui.Memo[time.Duration]
}

// ReadSpan collapses a SpanValue into a getter, as Read does for strings.
func ReadSpan[V SpanValue](v V) func() time.Duration {
	switch x := any(v).(type) {
	case time.Duration:
		return func() time.Duration { return x }
	case func() time.Duration:
		return x
	case *ui.Signal[time.Duration]:
		return x.Get
	case *ui.Memo[time.Duration]:
		return x.Get
	}
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.Int64 {
		d := time.Duration(rv.Int())
		return func() time.Duration { return d }
	}
	return func() time.Duration { return 0 }
}

// TimeValue is what a point-in-time property takes，形状同 SpanValue。约束里不写 ~，
// 因为 time.Time 是结构体，命名子类型在本库里没有，反射也读不回 time.Time。
type TimeValue interface {
	time.Time | func() time.Time | *ui.Signal[time.Time] | *ui.Memo[time.Time]
}

// ReadTime collapses a TimeValue into a getter, as Read does for strings.
func ReadTime[V TimeValue](v V) func() time.Time {
	switch x := any(v).(type) {
	case time.Time:
		return func() time.Time { return x }
	case func() time.Time:
		return x
	case *ui.Signal[time.Time]:
		return x.Get
	case *ui.Memo[time.Time]:
		return x.Get
	}
	return func() time.Time { return time.Time{} }
}

// Muted returns secondary text.
func Muted[V ui.StringValue](s V) ui.Element {
	return ui.Text(s).Style(style.TextColor(style.Palette.TextMuted))
}

// Numeric returns text whose digits roll on change.
func Numeric[V ui.StringValue](s V) ui.Element {
	return ui.Text(s).ContentTransition(ui.ContentTransition{Numeric: true})
}

// Log records a component state change at debug level.
func Log(component, event string, args ...any) {
	slog.Debug("crychic: "+component+" "+event, args...)
}

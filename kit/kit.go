// Package kit holds helpers three or more components share.
package kit

import (
	"log/slog"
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

// Arrive eases from a pose to rest on first build.
//
// 旧实现每帧读一条关键帧动画的当前值再算位移；1.0 的 s.Enter 就是「装配那一轮从哪儿来」，
// 由 ui.Animate 补间到元素本来的样子，所以一段关键帧被一个 Enter 属性替掉。
// style.Transform 不再有 Fade（原生把它去掉了），要淡入的调用方自己给 Enter 加 s.Opacity。
func Arrive(e ui.Element, from style.Transform, delay time.Duration) ui.Element {
	scale := from.Scale
	if scale == 0 {
		scale = 1
	}
	return e.Style(
		style.Enter(style.Translate(from.X, from.Y), style.Scale(scale)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut, Delay: delay},
			Pose:      true,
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

// Card returns the shared card surface.
//
// 只给表面，不给内衬：满幅内容的卡（代码块、文件卡、商品卡）故意贴着边框排布，
// 在这里装默认 Padding 会把它们撑开。要留白由调用方取档位
// theme.InsetCard.Pad(c)，这样同一个角色在各包里仍是一个数。
func Card() ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Shadow(Shade(0.06)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Radius(t.Radius), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: Shade(0.06)}))
}

// Settle rebuilds when e's laid-out read differs from used.
//
// 1.0 没有 c.Invalidate：视图不重跑，能要的只是「再画一帧」。这里改成绘制时比对、
// 不同就 RepaintNext，与旧写法一样是补偿装配那一轮量不到最终盒子的缺口。
// TODO(mygo 1.0): 调用点应改成在属性里读 e.Size()（它是 Reader，量变了属性自己更新），
// 那时这个助手就可以删掉。
func Settle(e ui.Element, used []float32, read func() []float32) {
	e.DrawOver(func(p *ui.Painter, _ ui.Rect) {
		if !slices.Equal(read(), used) {
			p.RepaintNext()
		}
	})
}

// Resting reports e still and no longer moving.
//
// 旧实现还会问「正被拖着吗」；1.0 里拖拽状态归 Draggable 的位移信号与 OnDragging 回调，
// 元素自己答不出来，所以这里只能回答「还在过渡吗」。调用点要把自己那份拖拽信号一起判掉。
func Resting(e ui.Element) bool {
	return !e.Transitioning().Peek()
}

// Slide keys content, sliding in toward the side moved to.
//
// 方向与身份都要跨帧记住，1.0 用信号替掉了 ui.Local；但 key 仍是装配时传进来的普通值，
// 要真正「换页就滑过去」，调用方得把页码换成信号，再由 DynamicOn 重挂这一段。
// TODO(mygo 1.0): 把 key 改成 ui.Reader[int] 并由调用点提供反应式的页码。
func Slide(key int, content func()) {
	c := ui.Current()
	t := c.Theme()
	box := ui.Box().Style(style.Overflow(style.Clip))
	shift := t.Space(8)
	if c.Direction() == ui.RightToLeft {
		shift = -shift
	}
	box.Children(func() {
		ui.DynamicOn(func() int { return key }, func(k int) {
			ui.Column().Key(k).Style(
				style.Enter(style.X(shift)),
				style.Exit(style.X(-shift)),
				ui.Animate(&ui.Transition{Animation: popSpring, Pose: true}),
			).Children(content)
		})
	})
}

// Inside clips fn to its box rounded by radius.
func Inside(radius float32, fn func(p *ui.Painter, r ui.Rect)) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) { p.Clip(r, min(radius, r.W/2, r.H/2), func() { fn(p, r) }) }
}

// Shade is black at alpha a, for shadows.
func Shade(a float32) style.Color { return style.RGBA(0, 0, 0, a) }

// Muted returns secondary text.
func Muted(s string) ui.Element {
	return ui.Text(s).Style(style.TextColor(style.Palette.TextMuted))
}

// Numeric returns text whose digits roll on change.
func Numeric(s string) ui.Element {
	return ui.Text(s).ContentTransition(ui.ContentTransition{Numeric: true})
}

// Log records a component state change at debug level.
func Log(component, event string, args ...any) {
	slog.Debug("crychic: "+component+" "+event, args...)
}

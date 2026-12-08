package shop

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AddToCartOptions word the button and its brief confirmation.
type AddToCartOptions struct{ Label, Added string }

// flightTime is how long the dot and check last.
const flightTime = 900 * time.Millisecond

// AddToCart adds with a flying dot and check; cue Pop.
func AddToCart(label string, added *bool, o AddToCartOptions) ui.Element {
	c := ui.Current()
	if label == "" || added == nil {
		panic(fmt.Sprintf("shop: AddToCart %q needs a label and state", label))
	}
	def(&o.Label, "Add to cart")
	def(&o.Added, "Added")
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.AlignSelf(s.Start))
	// 1.0 的组件只跑一次：飞行次数与起点放信号里，flying 做成 memo 让脸跟着变。
	flight := ui.NewSignal(0)
	since := ui.NewSignal(time.Time{})
	// tick 让到点小循环能重算：每轮 c.Now() 都被 memo 追踪，After 回调推进一次即再要一帧。
	tick := ui.NewSignal(0)
	flying := ui.NewMemoFunc(func() bool {
		tick.Get()
		return !since.Peek().IsZero() && c.Now().Sub(since.Peek()) < flightTime
	}, func(a, b bool) bool { return a == b })
	// dot 的脸与关键帧动画跨帧留着：重触发时 .Play 再跑一遍，不再靠元素上的 Keyframes。
	var dot ui.Element
	dotMade := false
	fly := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 450 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}})

	// 飞行未完时预约下一帧检查，到期自然落回非飞行态。
	ui.Effect(func() {
		if !flying.Get() {
			return
		}
		wait := flightTime - c.Now().Sub(since.Peek())
		if wait <= 0 {
			wait = time.Millisecond
		}
		cancel := c.After(wait, func() { tick.Set(tick.Peek() + 1) })
		ui.OnCleanup(cancel)
	})
	// 点击后要再显示一会儿「Added」，到时清掉起点。
	ui.Effect(func() {
		end := since.Get()
		if end.IsZero() {
			return
		}
		cancel := c.After(flightTime, func() {
			if since.Peek() == end {
				since.Set(time.Time{})
				tick.Set(tick.Peek() + 1)
			}
		})
		ui.OnCleanup(cancel)
	})

	root.Children(func() {
		b := kit.Press(ui.ButtonBase().Label(label).Style(s.ColumnStart(1), s.RowStart(1), s.Padding(t.Space(2), t.Space(4)), s.Radius(t.Radius)))
		// 底色是「悬停提亮 + 飞行转成功色」两层混色，1.0 用一个绑定式 Dynamic 表达，
		// 悬停经 wireHover 落进信号，颜色过渡交给 ui.Animate。
		hover := wireHover(b)
		b.Style(s.Dynamic(func() s.Attr {
			ink := t.Accent.Mix(t.AccentHover, unit(hover.Get())).Mix(t.Success, unit(flying.Get()))
			return s.Background(ink)
		}), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}), s.TextColor(s.Palette.AccentText))
		b.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph := ui.NewMemoFunc(func() string {
					if flying.Get() {
						return "check"
					}
					return "shopping-bag"
				}, func(a, b string) bool { return a == b })
				text := ui.NewMemoFunc(func() string {
					if flying.Get() {
						return o.Added
					}
					return o.Label
				}, func(a, b string) bool { return a == b })
				ui.Icon(func() *ui.SVG { return icon.Must(glyph.Get()) }).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
				ui.Text(text).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
			})
		})
		b.OnClick(func() {
			*added = true
			flight.Set(flight.Peek() + 1)
			since.Set(c.Now())
			tick.Set(tick.Peek() + 1)
			if dotMade {
				fly.Play([]ui.Keyframe{{Value: 0}, {At: 450 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}})
			}
			sound.Play(sound.Pop)
			kit.Log("AddToCart", "added", "times", flight.Get())
		})
		ui.Show(flying.Get, func() {
			dot = ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.Center), s.JustifySelf(s.Center), s.Radius(999), s.Background(s.Palette.Accent), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.Background)).
				Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Key(flight.Peek())
			dotMade = true
			// 关键帧值走绑定：位移/缩放/透明度都在绘制期读 fly，不再挂在元素上。
			dot.Style(s.X(func() float32 { return t.Space(20) * fly.Get() }), s.Y(func() float32 { return -t.Space(10) * fly.Get() * (2 - fly.Get()) }),
				s.ScaleX(func() float32 { return 1 - 0.5*fly.Get() }), s.ScaleY(func() float32 { return 1 - 0.5*fly.Get() }))
			dot.Style(ui.LiveOpacity(func() float32 { return 1 - fly.Get()*fly.Get() }))
		})
	})
	return root
}

package health

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CycleOptions word the ring; Period is bleeding days, default 5.
type CycleOptions struct {
	Title, Day, Next, Tomorrow string
	Phases                     [4]string
	Period                     int
}

// Cycle marks today on a ring of the cycle's days.
//
// day 收 kit.IntValue：跨到明天，指针、区间字样和「还有几天」都得自己走，视图只装配
// 一轮，收 int 就整屏停在今晚。length 是周期长度，随卡片重建。
func Cycle[V kit.IntValue](day V, length int, o CycleOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Cycle")
	read := kit.ReadInt(day)
	if o.Period == 0 {
		o.Period = 5
	}
	if length < 21 || length > 45 || read() < 1 || read() > length || o.Period < 2 || o.Period > 8 {
		panic(fmt.Sprintf("health: Cycle %q needs 21 to 45 days, a day within it and 2 to 8 period days", o.Title))
	}
	def(&o.Day, "Day %d")
	def(&o.Next, "Period in %d days")
	def(&o.Tomorrow, "Period tomorrow")
	for i, p := range [...]string{"Period", "Follicular", "Fertile", "Luteal"} {
		def(&o.Phases[i], p)
	}
	t := c.Theme()
	ovulation := length - 14
	phase := func(d int) int {
		switch {
		case d <= o.Period:
			return 0
		case d >= ovulation-5 && d <= ovulation+1:
			return 2
		case d < ovulation-5:
			return 1
		}
		return 3
	}
	inks := [4]s.Color{s.Palette.Danger, s.Palette.SurfaceHover, s.Palette.Success, t.SurfaceHover.Mix(t.Border, 0.5)}
	// 第几天决定落在哪个区间，区间决定强调色：第一步收进 memo，跨过边界那一刻跟着
	// day 走，不必在 handler 里挨个通知。ink 是它的第二步，只给画布上那枚指针用。
	now := ui.NewMemo(func() int { return phase(read()) })
	zoneInks := [4]s.Color{s.Palette.Danger, s.Palette.Accent, s.Palette.Success, s.Palette.Warning}
	ink := ui.NewMemo(func() s.Color { return zoneInks[now.Get()] })
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
		size := t.Space(44)
		wheel := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
		// 画到第几格是入场一次性（Keyframes 跑完停在 1），今天落在第几天是跟着 day 走的
		// 补间：1.0 的动画在组件体里做一次，绘制回调里 Peek 这一帧的值。
		grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		at := ui.AnimateTo(func() float32 { return float32(read()) }, ui.Smooth)
		wheel.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			w := size * 0.1
			cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w
			gap := float32(0.004)
			k := grow.Peek()
			for d := 1; d <= length; d++ {
				a, b := float32(d-1)/float32(length), float32(d)/float32(length)
				if a >= k {
					break
				}
				p.StrokePath(ring(cx, cy, rr).Trim(a+gap, min(b, k)-gap), w, inks[phase(d)])
			}
			th := 2 * math.Pi * (float64(at.Peek()) - 0.5) / float64(length)
			mx, my := cx+rr*float32(math.Sin(th)), cy-rr*float32(math.Cos(th))
			p.FillPath(ring(mx, my, w*0.75), s.Palette.Background)
			// Draw 里不建绑定，现取这一帧的颜色；换区间时指针正在补间，Effect 会一路
			// 索要重绘，颜色就跟着画上了。
			p.StrokePath(ring(mx, my, w*0.75), t.Space(0.5), ink.Peek())
		}))
		// Draw 不跟踪：入场与指针滑动的帧靠 Effect 索要重绘，动画停下就不再要。
		ui.Effect(func() { grow.Get(); at.Get(); wheel.Repaint() })
		wheel.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(func() string { return fmt.Sprintf(o.Day, read()) }).Style(s.FontSize(t.Rem(1.4)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
				// chip 收纯文本，换区间就得重建这一块；key 取区间号，与旧的 c.Key(now)
				// 同样让入场重放一次。颜色就按这个号现取，DynamicOn 的内容函数不跟踪，
				// 读 memo 只会读一次。
				ui.DynamicOn(now.Get, func(p int) {
					kit.Arrive(kit.Chip(o.Phases[p], zoneInks[p]), s.Transform{Scale: 0.7}, 0).Key(p)
				})
			})
		})
		// 「还剩几天」跟天数一样从 read() 现算，跨过最后一天那句话自己变成 Period tomorrow。
		kit.Muted(func() string {
			left := length - read() + 1
			if left == 1 {
				return o.Tomorrow
			}
			return fmt.Sprintf(o.Next, left)
		}).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
	})
	return root
}

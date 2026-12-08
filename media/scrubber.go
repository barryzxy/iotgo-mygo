package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrubberOptions tune a Scrubber.
type ScrubberOptions struct {
	// Step is a key's move; zero gives 1 s.
	Step time.Duration
}

// Scrubber scrubs pos; a preview frame rides over the track.
func Scrubber(label string, frames []*ui.Bitmap, pos *time.Duration, total time.Duration, o ScrubberOptions) ui.Element {
	c := ui.Current()
	pictures("Scrubber", label, frames)
	if pos == nil || total <= 0 || *pos < 0 || *pos > total || o.Step < 0 {
		panic(fmt.Sprintf("media: Scrubber %q needs a total above 0, a pos within it and a step not negative", label))
	}
	if o.Step == 0 {
		o.Step = time.Second
	}
	t := ui.Untrack(c.Theme)
	pw, ph := t.Space(28), t.Space(16)
	kw, h, side := t.Space(3.5), t.Space(1), t.Space(5)
	rtl := ui.Untrack(c.Direction) == ui.RightToLeft
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
	at := host(pos)
	// 滑杆吃秒数：宿主的时长镜像成秒信号，滑杆那头再写回。
	v := ui.NewSignal(at.Peek().Seconds())
	ui.Watch(at.Get, func(d, _ time.Duration) { v.Set(d.Seconds()) })
	// 指针在轨道上的 x 只在移动时记下；-1 表示还没划过。
	over := ui.NewSignal[float32](-1)
	return root.Children(func() {
		lane := ui.Box().Style(style.Width(style.Fill), style.Height(ph+t.Space(6)))
		s := ui.SliderBase(v, 0, total.Seconds(), ui.SliderOptions{Step: o.Step.Seconds()}).Label(label).Style(style.Width(style.Fill), style.Height(side), style.Padding(0, kw/2, 0, kw/2))
		hot := kit.Hover(s)
		held := kit.Pressed(s)
		// 悬停位置只有 OnPointerMove 报：1.0 把没按下的 Move 交给 hover，
		// OnPointer 只在按下的那条链上收得到。别再挂 OnHover：那会顶掉
		// kit.Hover 的那一个，hot 就永远不亮了。
		s.OnPointerMove(func(x, _ float32) { over.Set(x) })
		s.OnPointer(func(ev ui.PointerEvent) {
			// 松手时移动只发给被按的元素，收起预览要靠这里。
			if ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel {
				over.Set(-1)
			}
		})
		s.OnChange(func() {
			at.Set(time.Duration(v.Peek() * float64(time.Second)))
			root.SetChanged()
		})
		b := s.LayoutBounds()
		kit.Settle(s, []float32{b.W}, func() []float32 { return []float32{s.LayoutBounds().W} })
		played := func() float32 { return float32(v.Get() / total.Seconds()) }
		// 预览落在指针处（悬停且没拖），否则跟着播放位置。
		f := func() float32 {
			if x := over.Get(); x >= 0 && hot.Get() && !held.Get() {
				if w := s.LayoutBounds().W; w > kw {
					q := max(0, min(1, (x-kw/2)/(w-kw)))
					if rtl {
						q = 1 - q
					}
					return q
				}
			}
			return played()
		}
		shown := func() bool { return held.Get() || hot.Get() && over.Get() >= 0 || s.FocusWithin() }
		lit := ui.AnimateTo(func() float32 { return unit(shown()) }, ui.Snappy)
		s.Children(func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
				y := (side - h) / 2
				ui.Box().Style(style.Position(style.Absolute), style.InsetStart(0), style.InsetEnd(0), style.Top(y), style.Height(h), style.Radius(999), style.Background(style.Palette.Border))
				ui.Box().Style(style.Position(style.Absolute), style.InsetStart(0), style.Top(y), style.Height(h), style.Radius(999), style.Background(style.Palette.Accent),
					style.Width(func() style.Length { return style.Percent(100 * played()) }))
				dx := -kw / 2
				if rtl {
					dx = kw / 2
				}
				thumb := ui.Box().Style(style.Position(style.Absolute), style.Radius(999), style.Background(style.Palette.Accent),
					style.InsetStart(func() style.Length { return style.Percent(100 * played()) }), style.Top((side-kw)/2), style.Width(kw), style.Height(kw), style.X(dx))
				thumb.Style(style.Scale(func() float32 {
					if held.Get() || hot.Get() || s.FocusWithin() {
						return 1.3
					}
					return 1
				}), ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}))
			})
		})
		released(s, "Scrubber", func() float64 { return v.Peek() })
		card := ui.Column().Style(style.Position(style.Absolute), style.Top(0), style.InsetStart(0), style.Width(pw), style.Gap(t.Space(1)), style.Align(style.Center), style.Origin(0.5, 1),
			style.X(func() float32 {
				w := s.LayoutBounds().W
				mid := kw/2 + f()*(w-kw)
				if rtl {
					mid = w - mid
				}
				return max(0, min(w-pw, mid-pw/2))
			}), style.Opacity(lit.Get), style.Scale(func() float32 { return 1 - 0.06*(1-lit.Get()) }))
		// 预览画在滑杆上面：不让指针落在它身上，否则它挡住滑杆的 hover，
		// 位置就查不出来了。
		card.IgnoreInput(true)
		lane.Children(func() {
			card.Children(func() {
				ui.Box().Style(style.Width(pw), style.Height(ph)).Style(style.Radius(t.Radius), style.Overflow(style.Clip), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Surface)).Children(func() {
					// 帧号跟着预览位置翻，旧的交给进出淡出。
					ui.DynamicOn(func() int { return min(len(frames)-1, int(f()*float32(len(frames)))) }, func(k int) {
						ui.Image(frames[k]).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill), style.Enter(style.Opacity(0)), style.Exit(style.Opacity(0)),
							ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: ui.Snappy})).Key(k)
					})
				})
				kit.Numeric(func() string { return clock(time.Duration(float64(f()) * float64(total))) }).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.TextMuted))
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween)).Children(func() {
			kit.Numeric(func() string { return clock(at.Peek()) }).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.TextMuted))
			kit.Numeric(clock(total)).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.TextMuted))
		})
	})
}

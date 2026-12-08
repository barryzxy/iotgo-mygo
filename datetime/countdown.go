package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CountdownOptions tune a Countdown.
type CountdownOptions struct {
	// Start, Pause and Reset are button copy.
	Start, Pause, Reset string
}

// Countdown runs a ring down to zero, then cues Warning.
func Countdown(total time.Duration, o CountdownOptions) ui.Element {
	c := ui.Current()
	if total <= 0 {
		panic(fmt.Sprintf("datetime: Countdown total %v must be positive", total))
	}
	def(&o.Start, "Start")
	def(&o.Pause, "Pause")
	def(&o.Reset, "Reset")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.AlignSelf(style.Start), style.Align(style.Center), style.Gap(t.Space(3)))
	// 跑没跑、跑到哪、还剩多久都是信号：环和按钮读它们，视图只装配一轮。
	running := ui.NewSignal(false)
	ends := ui.NewSignal(time.Time{})
	left := ui.NewSignal(total)
	// tick 每一步只等下一个整秒边界，秒数才会整格往下跳；停下就断链，
	// 静止的倒计时不再醒来。链在组件离场时也撤掉。
	var cancel func()
	var tick func()
	tick = func() {
		if !running.Peek() {
			return
		}
		rem := max(ends.Peek().Sub(c.Now()), 0)
		left.Set(rem)
		if rem == 0 {
			running.Set(false)
			sound.Play(sound.Warning)
			root.SetChanged()
			kit.Log("Countdown", "done")
			return
		}
		cancel = c.After(min(rem, rem%time.Second+time.Millisecond), tick)
	}
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	return root.Children(func() {
		ring(func() float32 { return float32(left.Get()) / float32(total) }, func() style.Color { return style.Palette.Accent }, func() {
			kit.Numeric(func() string { return clock(left.Get()) }).Style(style.FontSize(t.Rem(1.75)), style.FontWeight(600))
		})
		ui.Row().Style(style.Gap(t.Space(2))).Children(func() {
			// 开始与暂停是同一个位置上的两副脸：跑起来就换一颗，状态读信号。
			// 三颗按钮各自带走一声 Tap，OnClick 是单槽，所以用 kit.Click 挂动作。
			ui.Show(running.Get, func() {
				kit.Click(button.Outline(o.Pause), sound.Tap, func() {
					running.Set(false)
					root.SetChanged()
					kit.Log("Countdown", "paused")
				})
			}, func() {
				kit.Click(button.Solid(o.Start).Disabled(func() bool { return left.Get() == 0 }), sound.Tap, func() {
					ends.Set(c.Now().Add(left.Peek()))
					running.Set(true)
					root.SetChanged()
					kit.Log("Countdown", "started")
					tick()
				})
			})
			kit.Click(button.Ghost(o.Reset).Disabled(func() bool { return left.Get() == total }), sound.Tap, func() {
				left.Set(total)
				running.Set(false)
				root.SetChanged()
				kit.Log("Countdown", "reset")
			})
		})
	})
}

// clock writes d as minutes and seconds, rounding up.
func clock(d time.Duration) string {
	s := int64((d + time.Second - 1) / time.Second)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

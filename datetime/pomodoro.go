package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PomodoroOptions tune a Pomodoro.
type PomodoroOptions struct {
	// Work and Break default to 25 and 5 minutes.
	Work, Break time.Duration
	// Phase names and button copy.
	Focus, Rest, Start, Pause string
}

// Pomodoro alternates work and break; each switch cues Notify.
func Pomodoro(o PomodoroOptions) ui.Element {
	c := ui.Current()
	if o.Work == 0 {
		o.Work = 25 * time.Minute
	}
	if o.Break == 0 {
		o.Break = 5 * time.Minute
	}
	if o.Work < 0 || o.Break < 0 {
		panic(fmt.Sprintf("datetime: Pomodoro phases %v and %v must be positive", o.Work, o.Break))
	}
	def(&o.Focus, "Focus")
	def(&o.Rest, "Break")
	def(&o.Start, "Start")
	def(&o.Pause, "Pause")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(t.Space(3)))
	// 相位、剩余与跑没跑都是信号：环、字与按钮读它们，视图只装配一轮。
	resting := ui.NewSignal(false)
	running := ui.NewSignal(false)
	ends := ui.NewSignal(time.Time{})
	left := ui.NewSignal(o.Work)
	// 一段走完就翻到另一段：相位、时长与铃声一起换，链子接着走。
	var cancel func()
	var tick func()
	span := func() time.Duration {
		if resting.Peek() {
			return o.Break
		}
		return o.Work
	}
	turn := func() {
		resting.Set(!resting.Peek())
		d := span()
		left.Set(d)
		ends.Set(c.Now().Add(d))
		sound.Play(sound.Notify)
		root.SetChanged()
		kit.Log("Pomodoro", "switched", "resting", resting.Peek())
	}
	tick = func() {
		if !running.Peek() {
			return
		}
		rem := max(ends.Peek().Sub(c.Now()), 0)
		left.Set(rem)
		if rem == 0 {
			turn()
		}
		// 每一步只等下一个整秒边界，秒数才整格往下跳。
		wait := left.Peek()
		cancel = c.After(min(wait, wait%time.Second+time.Millisecond), tick)
	}
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	return root.Children(func() {
		face := ring(func() float32 { return float32(left.Get()) / float32(span()) }, func() s.Color {
			// 颜色在 Draw 里取，所以只 Peek；换边那一下由下面的 effect 补帧。
			if resting.Peek() {
				return s.Palette.Success
			}
			return s.Palette.Accent
		}, func() {
			ui.Column().Style(s.Align(s.Center)).Children(func() {
				kit.Numeric(func() string { return clock(left.Get()) }).Style(s.FontSize(t.Rem(1.75)), s.FontWeight(600))
				kit.Muted(func() string {
					if resting.Get() {
						return o.Rest
					}
					return o.Focus
				}).ContentTransition(ui.ContentTransition{})
			})
		})
		// 专注与休息一换，环要重描一次：Draw 只 Peek，不会自己跟着信号。
		ui.Effect(func() {
			resting.Get()
			face.Repaint()
		})
		ui.Show(running.Get, func() {
			// 按钮自带一声 Tap，OnClick 是单槽，宿主挂动作就用 kit.Click 补回来。
			kit.Click(button.Outline(o.Pause), sound.Tap, func() {
				running.Set(false)
				root.SetChanged()
				kit.Log("Pomodoro", "paused")
			})
		}, func() {
			kit.Click(button.Solid(o.Start), sound.Tap, func() {
				ends.Set(c.Now().Add(left.Peek()))
				running.Set(true)
				root.SetChanged()
				kit.Log("Pomodoro", "started")
				tick()
			})
		})
	})
}

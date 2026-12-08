package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StopwatchOptions tune a Stopwatch.
type StopwatchOptions struct {
	// Button copy; Lap formats the lap number in.
	Start, Stop, Lap, Reset string
}

// Stopwatch counts up with start, lap and reset.
func Stopwatch(o StopwatchOptions) ui.Element {
	c := ui.Current()
	def(&o.Start, "Start")
	def(&o.Stop, "Stop")
	def(&o.Lap, "Lap %d")
	def(&o.Reset, "Reset")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(3)), s.MinWidth(t.Space(64)))
	// 跑没跑、起点、已停的累计、圈时与「此刻」都是信号：秒数以 10ms 一格自己往前走，
	// 视图只装配一轮，停表的读数由这些信号带着重画。
	running := ui.NewSignal(false)
	from := ui.NewSignal(time.Time{})
	banked := ui.NewSignal(time.Duration(0))
	// 圈时是切片，不能坐信号（信号的值要比得了），所以留在闭包里，条数当信号。
	var laps []time.Duration
	lapCount := ui.NewSignal(0)
	now := ui.NewSignal(c.Now())
	var cancel func()
	var tick func()
	tick = func() {
		if !running.Peek() {
			return
		}
		now.Set(c.Now())
		cancel = c.After(10*time.Millisecond, tick)
	}
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	// 读数把停表累计和这一段的走动加在一起：停着的时候链子不再续，窗口不会为静止的读数醒。
	elapsed := func() time.Duration {
		d := banked.Get()
		if running.Get() {
			d += now.Get().Sub(from.Get())
		}
		return d
	}
	start := func() {
		from.Set(c.Now())
		running.Set(true)
		tick()
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Stopwatch", "running", "on", true)
	}
	stop := func() {
		banked.Set(banked.Peek() + c.Now().Sub(from.Peek()))
		running.Set(false)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Stopwatch", "running", "on", false)
	}
	return root.Children(func() {
		kit.Numeric(func() string { return stopwatch(elapsed()) }).Style(s.FontSize(t.Rem(2.25)), s.FontWeight(600))
		ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
			// 开始和停止共用一颗位置：跟按钮同一件事，随跑没跑换字。
			ui.Show(running.Get, func() {
				act(o.Stop, true).OnClick(stop)
			}, func() {
				act(o.Start, true).OnClick(start)
			})
			// 圈号写在按钮上，跟着圈数变，所以整颗在圈数上重建。
			ui.DynamicOn(lapCount.Get, func(int) {
				act(fmt.Sprintf(o.Lap, len(laps)+1), false).Disabled(func() bool { return !running.Get() }).OnClick(func() {
					laps = append(laps, elapsed())
					lapCount.Set(len(laps))
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("Stopwatch", "lap", "count", len(laps))
				})
			})
			act(o.Reset, false).Disabled(func() bool { return running.Get() || elapsed() == 0 }).OnClick(func() {
				banked.Set(0)
				laps = nil
				lapCount.Set(0)
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("Stopwatch", "reset")
			})
		})
		// 圈表倒序挂着，新的一圈从上面滑进来。
		ui.DynamicOn(lapCount.Get, func(int) {
			for i := len(laps) - 1; i >= 0; i-- {
				split := laps[i]
				if i > 0 {
					split -= laps[i-1]
				}
				kit.Arrive(ui.Row().Key(i).Style(s.Width(s.Fill)), s.Transform{Y: -t.Space(2)}, 0).Children(func() {
					kit.Muted(fmt.Sprintf(o.Lap, i+1)).Style(s.Grow(1))
					ui.Text(stopwatch(split))
				})
			}
		})
	})
}

// stopwatch writes d as minutes, seconds and hundredths.
func stopwatch(d time.Duration) string {
	cs := d.Milliseconds() / 10
	return fmt.Sprintf("%02d:%02d.%02d", cs/6000, cs/100%60, cs%100)
}

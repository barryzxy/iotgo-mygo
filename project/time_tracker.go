package project

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimeTrackerOptions are the tracker labels; Task names the work.
type TimeTrackerOptions struct{ Start, Stop, Task, Running, Paused string }

// TimeTracker starts and stops with total; cue Toggle.
func TimeTracker(running *bool, total *time.Duration, o TimeTrackerOptions) ui.Element {
	c := ui.Current()
	if running == nil || total == nil || *total < 0 {
		panic("project: TimeTracker needs state")
	}
	def(&o.Start, "Start")
	def(&o.Stop, "Stop")
	def(&o.Task, "Time tracked")
	def(&o.Running, "Running")
	def(&o.Paused, "Paused")
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3)))
	// 起停与起始时刻各一条信号：宿主 *bool 经 ptrBool 映射过来，发起时刻自己
	// 持有；读数、圆环色、tag 与按钮脸都读它们。
	runningSig := ptrBool(running)
	// 装配期不写信号：起跑时刻直接算成初值，跑着的就从装配这一刻开始计。
	var started time.Time
	if runningSig.Peek() {
		started = c.Now()
	}
	startedSig := ui.NewSignal(started)
	// 走秒：跑着时推 tick，读数的 memo 盯它；停机后 arm 不再排下一次，
	// 关机时用 OnCleanup 撤掉还没到的那一次。
	tick := ui.NewSignal(0)
	var cancel func()
	var arm func()
	arm = func() {
		// 先撤旧的一颗：停机再开机时，上一次排的定时器若还在，会多推一格。
		if cancel != nil {
			cancel()
			cancel = nil
		}
		if !runningSig.Peek() {
			return
		}
		// 读数只显示整秒，所以下一次刷新要落在「存量 + 已跑」跨过整秒的那一刻，
		// 而不是固定一秒之后：固定一格会在半秒处读一次（1.5s 存 + 1.5s 跑只剩 2 秒）。
		// 余数分开取模再相加，免得存量逼近上限时相加溢出。
		rem := (*total%time.Second + c.Now().Sub(startedSig.Peek())%time.Second) % time.Second
		cancel = c.After(time.Second-rem, func() {
			tick.Set(tick.Peek() + 1)
			arm()
		})
	}
	arm()
	// 宿主在别处把 running 拨真时走这一手：上一轮的起跑时刻不能沿用，
	// 否则停机前那段会被再算一遍。停机那一手把 started 清成零值，这里只认零值。
	ui.Watch(runningSig.Get, func(v, was bool) {
		if v && !was && startedSig.Peek().IsZero() {
			startedSig.Set(c.Now())
			arm()
		}
	})
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	// Seconds add without overflow; Durations near the limit would not.
	clock := ui.NewMemo(func() string {
		tick.Get()
		secs := int64(*total / time.Second)
		if runningSig.Get() {
			elapsed := c.Now().Sub(startedSig.Get())
			frac := *total%time.Second + elapsed%time.Second
			secs += int64(elapsed/time.Second) + int64(frac/time.Second)
		}
		return fmt.Sprintf("%d:%02d:%02d", secs/3600, secs/60%60, secs%60)
	})
	ink := ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Success, unit(runningSig.Get())) }, ui.Snappy)
	root.Children(func() {
		ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(func() s.Color { return ink.Get().Alpha(0.14) }), s.TextColor(ink.Get)).
			Children(func() { glyph("timer", 18) })
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Text(o.Task).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				// 跑/停以 Show 换那颗 tag，各用当场的墨色，别在装配时定死。
				ui.Show(func() bool { return runningSig.Get() }, func() {
					kit.Arrive(tag(o.Running, t.Success), s.Transform{Scale: 0.8}, 0)
				}, func() {
					tag(o.Paused, t.TextMuted)
				})
			})
			ui.Text(clock).Style(s.Font("monospace"), s.FontSize(t.Rem(1.4)), s.FontWeight(s.Bold))
		})
		// 标签跟着开关走：跑着时这颗按钮说的是「停」，否则「开始」。
		// 旧写法把 o.Start 钉死，点了开始就再也找不到「停」。
		b := kit.Press(ui.ButtonBase().Label(func() string {
			if runningSig.Get() {
				return o.Stop
			}
			return o.Start
		}).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.TextColor(s.Palette.AccentText))).Key("toggle")
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			// 从主题读：这一色接着要混向文本色，而 Color.Mix 把 palette
			// 符号色当黑色参与混合，混出来就不是「hover 亮一格」而是闪黑块。
			fill := t.Accent
			if runningSig.Get() {
				fill = t.Danger
			}
			return fill.Mix(t.Text, 0.12*unit(bHot.Get()))
		}, ui.Snappy).Get))
		b.Children(func() {
			ui.Show(func() bool { return runningSig.Get() }, func() {
				kit.Arrive(glyph("square", 16), s.Transform{Scale: 0.5, Rotate: -45}, 0)
			}, func() {
				kit.Arrive(glyph("play", 16), s.Transform{Scale: 0.5, Rotate: -45}, 0)
			})
		})
		b.OnClick(func() {
			if runningSig.Peek() {
				elapsed := c.Now().Sub(startedSig.Peek())
				if elapsed > time.Duration(math.MaxInt64)-*total {
					panic("project: TimeTracker total overflow")
				}
				*total += elapsed
				startedSig.Set(time.Time{})
				runningSig.Set(false)
			} else {
				startedSig.Set(c.Now())
				runningSig.Set(true)
			}
			// 开关拨完统一排定时器：停机时 arm 会先撤掉还挂着的那颗，开机时再排新的。
			arm()
			tick.Set(tick.Peek() + 1)
			sound.Play(sound.Toggle)
			kit.Log("TimeTracker", "toggled", "running", runningSig.Peek())
		})
	})
	return root
}

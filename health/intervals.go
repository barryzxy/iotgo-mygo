package health

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IntervalsOptions word the timer; Round takes round and rounds.
type IntervalsOptions struct{ Work, Rest, Round, Start, Pause, Reset, Done string }

type intervalState struct {
	round         int
	resting, done bool
	running       bool
	ends          time.Time
	left          time.Duration
}

// Intervals alternates work and rest for rounds; cue Notify.
func Intervals(work, rest time.Duration, rounds int, o IntervalsOptions) (root, run, reset ui.Element) {
	c := ui.Current()
	if work < time.Second || rest < time.Second || work > time.Hour || rest > time.Hour || rounds < 1 || rounds > 50 {
		panic(fmt.Sprintf("health: Intervals needs work and rest of 1 s to 1 h and 1 to 50 rounds, got %v, %v, %d", work, rest, rounds))
	}
	def(&o.Work, "Work")
	def(&o.Rest, "Rest")
	def(&o.Round, "Round %d of %d")
	def(&o.Start, "Start")
	def(&o.Pause, "Pause")
	def(&o.Reset, "Reset")
	def(&o.Done, "Done")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	fresh := func() intervalState { return intervalState{round: 1, left: work} }
	// 整套计时机收进一条信号：它是可比较的结构体，Set 一次就把阶段、回合、剩余
	// 一起广播出去，绑在文本与水面上的取值函数自然跟着走（视图只装配一轮）。
	st := ui.NewSignal(fresh())
	// 剩余秒数是从钟面推出来的，机器不动它也可能变，所以单独一条信号，由推进机器的
	// 那几处显式抄写：帧循环、开始/暂停、重置。
	secs := ui.NewSignal[int64](int64((work + time.Second - 1) / time.Second))
	sync := func() {
		v := st.Peek()
		if v.running {
			secs.Set(secondsLeft(v.ends, c.Now()))
		} else {
			secs.Set(int64((v.left + time.Second - 1) / time.Second))
		}
	}
	// 旧写法在每轮装配时把机器推到当前钟点，再 c.After 约下一帧；1.0 装配只有一次，
	// 推进与发声搬到帧循环里，跑完一回合就自己停。
	loop := ui.OnFrame(func(f ui.Frame) bool {
		v := st.Peek()
		if !v.running {
			return false
		}
		now := c.Now()
		changed := false
		for v.running && !now.Before(v.ends) {
			at := v.ends
			switch {
			case v.resting:
				v.round, v.resting, v.ends, v.left = v.round+1, false, at.Add(work), work
			case v.round == rounds:
				v.running, v.done, v.left = false, true, 0
			default:
				v.resting, v.ends, v.left = true, at.Add(rest), rest
			}
			changed = true
			sound.Play(sound.Notify)
			kit.Log("Intervals", "phase", "round", v.round, "resting", v.resting, "done", v.done)
		}
		if changed {
			st.Set(v)
		}
		sync()
		return v.running
	})
	phase := ui.NewMemo(func() string {
		v := st.Get()
		switch {
		case v.done:
			return o.Done
		case v.resting:
			return o.Rest
		}
		return o.Work
	})
	ink := ui.NewMemo(func() s.Color {
		v := st.Get()
		if v.done || v.resting {
			return s.Palette.Success
		}
		return s.Palette.Danger
	})
	// share 是水面：读 secs 与状态，休息段用 rest 计时；dial 把它收进补间绑定。
	// ui.FloatValue 收的是 func() float64，不是 float32，所以这里算 float64。
	share := func() float64 {
		v := st.Get()
		span := work
		if v.resting {
			span = rest
		}
		return float64(secs.Get()) / span.Seconds()
	}
	root.Children(func() {
		dial(t.Space(40), share, ink, func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				// 阶段字样换了就重新入场，跟旧写法靠 c.Now 轮轮重建的效果一致。
				ui.DynamicOn(phase.Get, func(p string) {
					kit.Arrive(ui.Text(p).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(ink), s.MaxWidth(t.Space(28)), s.SingleLine(true)), s.Transform{Scale: 0.7}, 0).Key(p)
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(1.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(func() string { return clock(secs.Get()) }).Style(s.Font("monospace"), s.FontSize(t.Rem(1.7)), s.FontWeight(s.Bold), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true}).Key("clock")
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(func() string { return fmt.Sprintf(o.Round, st.Get().round, rounds) }).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true))
			// 走过的回合数是 finished/rounds：正在做的这一回合不算，做完时算满。
			meter(func() float64 {
				v := st.Get()
				finished := v.round - 1
				if v.done {
					finished = rounds
				}
				return float64(finished) / float64(rounds)
			}, s.Palette.Success)
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			word := ui.NewMemo(func() string {
				if st.Get().running {
					return o.Pause
				}
				return o.Start
			})
			mark := ui.NewMemo(func() string {
				if st.Get().running {
					return "pause"
				}
				return "play"
			})
			run = kit.Press(ui.ButtonBase().Label(word).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true)).Disabled(func() bool { return st.Get().done })).Key("run")
			runHot := wireHover(run)
			run.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(runHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
			run.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.DynamicOn(mark.Get, func(m string) { glyph(m, 16).Key(m) })
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(word).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			run.OnClick(func() {
				v := st.Peek()
				if v.done {
					return
				}
				now := c.Now()
				if v.running {
					v.left, v.running = v.ends.Sub(now), false
				} else {
					v.ends, v.running = now.Add(v.left), true
				}
				st.Set(v)
				sync()
				if v.running {
					loop.Start()
				}
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("Intervals", "toggled", "running", v.running)
			})
			reset = kit.Press(ui.ButtonBase().Label(o.Reset).Style(s.Padding(t.Space(2), t.Space(4)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.NoShrink(true))).Key("reset")
			resetHot := wireHover(reset)
			reset.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(resetHot.Get())) }, ui.Snappy).Get))
			reset.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph("rotate-ccw", 14)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Reset).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			reset.OnClick(func() {
				st.Set(fresh())
				sync()
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("Intervals", "reset")
			})
		})
	})
	return root, run, reset
}

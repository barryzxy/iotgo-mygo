package learn

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StudyTimerOptions set the phases, the goal and the copy.
type StudyTimerOptions struct {
	Focus, Rest                                 time.Duration
	Goal                                        int
	Start, Pause, Skip, Working, Resting, Count string
}

// StudyTimer runs focus and break, counting sessions; cue Notify.
//
// 计时全靠一个 c.After 链：跑着时每秒走一步，暂停就停步（不再要帧）。
// 阶段、剩余秒和会话数都是信号，表盘、圆点与文字读它们，视图不再重建。
func StudyTimer(sessions *int, o StudyTimerOptions) (root, run, skip ui.Element) {
	c := ui.Current()
	if o.Focus == 0 {
		o.Focus = 25 * time.Minute
	}
	if o.Rest == 0 {
		o.Rest = 5 * time.Minute
	}
	if o.Goal == 0 {
		o.Goal = 4
	}
	if sessions == nil || *sessions < 0 || o.Focus < time.Second || o.Rest < time.Second || o.Focus > 24*time.Hour || o.Rest > 24*time.Hour || o.Goal < 1 || o.Goal > 12 {
		panic("learn: StudyTimer needs sessions of at least 0, phases of 1 s to 24 h and a goal of 1 to 12")
	}
	def(&o.Start, "Start")
	def(&o.Pause, "Pause")
	def(&o.Skip, "Skip")
	def(&o.Working, "Focus")
	def(&o.Resting, "Break")
	def(&o.Count, "%d of %d sessions")
	t := ui.Untrack(c.Theme)
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	count := ptrInt(sessions)
	resting := ui.NewSignal(false)
	running := ui.NewSignal(false)
	left := ui.NewSignal(o.Focus)
	whole := func(d time.Duration) int64 { return int64((d + time.Second - 1) / time.Second) }
	secs := ui.NewSignal(whole(o.Focus))
	// ends is where the running phase stops; only the ticker and the buttons read it.
	var ends time.Time
	var cancel func()
	// next ends the phase; a focus counts only when finished.
	next := func(finished bool, at time.Time) {
		if resting.Peek() {
			resting.Set(false)
			running.Set(false)
			left.Set(o.Focus)
			secs.Set(whole(o.Focus))
			ends = time.Time{}
			return
		}
		if finished && count.Peek() < math.MaxInt {
			count.Set(count.Peek() + 1)
		}
		resting.Set(true)
		left.Set(o.Rest)
		secs.Set(whole(o.Rest))
		if running.Peek() {
			ends = at.Add(o.Rest)
		}
	}
	// step walks the clock once and arms the next step only while running.
	var step func()
	step = func() {
		if !running.Peek() {
			return
		}
		now := c.Now()
		for running.Peek() && !now.Before(ends) {
			next(true, ends)
			sound.Play(sound.Notify)
			kit.Log("StudyTimer", "phase", "rest", resting.Peek(), "sessions", count.Peek())
			now = c.Now()
		}
		if running.Peek() {
			secs.Set(max(0, int64(math.Ceil(ends.Sub(now).Seconds()))))
			cancel = c.After(time.Second, step)
		}
	}
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	})
	// arm restarts the chain, dropping whatever step was pending.
	arm := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		step()
	}
	ink := func() s.Color {
		if resting.Get() {
			return t.Success
		}
		return t.Accent
	}
	share := func() float32 {
		span := o.Focus
		if resting.Get() {
			span = o.Rest
		}
		return float32(float64(secs.Get()) / span.Seconds())
	}
	root.Children(func() {
		dial(t.Space(40), share, ink, func() {
			ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(ui.AnimateColorTo(ink, ui.Snappy).Get)).Children(func() {
					ui.Show(func() bool { return !resting.Get() }, func() {
						kit.Arrive(glyph("brain", 14), s.Transform{Scale: 0.5}, 0)
					}, func() {
						kit.Arrive(glyph("coffee", 14), s.Transform{Scale: 0.5}, 0)
					})
					ui.Text(func() string {
						if resting.Get() {
							return o.Resting
						}
						return o.Working
					}).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.MaxWidth(t.Space(26)), s.SingleLine(true))
				})
				kit.Numeric(func() string { return clock(secs.Get()) }).Style(s.Font("monospace"), s.FontSize(t.Rem(1.7)), s.FontWeight(s.Bold), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
		ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
			for i := range o.Goal {
				i := i
				on := func() bool { return i < count.Get() }
				d := ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.NoShrink(true), s.Radius(999)).Key(i)
				d.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.SurfaceHover.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
				k := ui.AnimateTo(func() float32 { return 1 + 0.4*unit(on()) }, ui.Bouncy)
				d.Style(s.ScaleX(k.Get), s.ScaleY(k.Get))
			}
		})
		kit.Muted(func() string { return fmt.Sprintf(o.Count, min(count.Get(), o.Goal), o.Goal) }).Style(s.FontSize(t.Rem(0.76)), s.NoShrink(true))
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			run = kit.Press(ui.ButtonBase().Label(func() string {
				if running.Get() {
					return o.Pause
				}
				return o.Start
			}).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true))).Key("run")
			runHot := kit.Hover(run)
			run.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return ink().Mix(t.AccentHover, 0.3*unit(runHot.Get()))
			}, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
			run.Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.Show(func() bool { return !running.Get() }, func() {
						glyph("play", 16)
					}, func() {
						glyph("pause", 16)
					})
					ui.Text(func() string {
						if running.Get() {
							return o.Pause
						}
						return o.Start
					}).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			run.OnClick(func() {
				if running.Peek() {
					left.Set(max(0, ends.Sub(c.Now())))
					running.Set(false)
					secs.Set(whole(left.Peek()))
				} else {
					ends = c.Now().Add(left.Peek())
					running.Set(true)
					arm()
				}
				sound.Play(sound.Tap)
				kit.Log("StudyTimer", "toggled", "running", running.Peek())
			})
			skip = kit.Press(ui.ButtonBase().Label(o.Skip).Style(s.Padding(t.Space(2), t.Space(4)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.NoShrink(true))).Key("skip")
			skipHot := kit.Hover(skip)
			skip.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(skipHot.Get()))
			}, ui.Snappy).Get))
			skip.Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph("skip-forward", 14)
					ui.Text(o.Skip).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			skip.OnClick(func() {
				next(false, c.Now())
				arm()
				sound.Play(sound.Tick)
				kit.Log("StudyTimer", "skipped", "rest", resting.Peek())
			})
		})
	})
	return root, run, skip
}

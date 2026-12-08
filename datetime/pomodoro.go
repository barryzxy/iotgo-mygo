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
	t := c.Theme()
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(t.Space(3)))
	resting := ui.NewSignal(false)
	running := ui.NewSignal(false)
	ends := ui.NewSignal(time.Time{})
	left := ui.NewSignal[time.Duration](o.Work)
	now := c.Now()
	if *running {
		left.Set(max(ends.Sub(now), 0))
		if left.Peek() == 0 {
			*resting = !*resting
			left.Set(o.Work)
			if *resting {
				left.Set(o.Break)
			}
			*ends = now.Add(left.Peek())
			sound.Play(sound.Notify)
			root.SetChanged()
			kit.Log("Pomodoro", "switched", "resting", *resting)
		}
		c.After(min(left.Peek(), left.Peek()%time.Second+time.Millisecond))
	}
	phase, span, tint := o.Focus, o.Work, s.Palette.Accent
	if *resting {
		phase, span, tint = o.Rest, o.Break, s.Palette.Success
	}
	return root.Children(func() {
		ring(float32(left.Peek())/float32(span), tint, func() {
			ui.Column().Style(s.Align(s.Center)).Children(func() {
				kit.Numeric(clock(left.Peek())).Style(s.FontSize(t.Rem(1.75)), s.FontWeight(600))
				kit.Muted(phase).ContentTransition(ui.ContentTransition{})
			})
		})
		if *running {
			button.Outline(o.Pause).OnClick(func() {
				*running = false
				root.SetChanged()
				kit.Log("Pomodoro", "paused")
			})
		} else if button.Solid(o.Start).Clicked() {
			*ends, *running = now.Add(left.Peek()), true
			root.SetChanged()
			kit.Log("Pomodoro", "started")
		}
	})
}

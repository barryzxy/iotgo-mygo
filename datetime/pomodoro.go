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
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(t.Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	resting := ui.Local(root, "resting", func() bool { return false })
	running := ui.Local(root, "running", func() bool { return false })
	ends := ui.Local(root, "ends", func() time.Time { return time.Time{} })
	left := ui.NewSignal[time.Duration](o.Work)
	now := c.Now()
	if *running {
		// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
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
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(min(left.Peek(), left.Peek()%time.Second+time.Millisecond))
	}
	phase, span, tint := o.Focus, o.Work, s.Palette.Accent
	if *resting {
		phase, span, tint = o.Rest, o.Break, s.Palette.Success
	}
	return root.Children(func() {
		ring(float32(left.Peek())/float32(span), tint, func() {
			ui.Column().Style(s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(clock(left.Peek())).Style(s.FontSize(t.Rem(1.75)), s.FontWeight(600))
				kit.Muted(phase).ContentTransition(ui.ContentTransition{})
			})
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if *running {
			// TODO(mygo 1.0): this handler changes *running, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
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

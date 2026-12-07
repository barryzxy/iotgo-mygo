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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.AlignSelf(style.Start), style.Align(style.Center), style.Gap(t.Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	running := ui.Local(root, "running", func() bool { return false })
	ends := ui.Local(root, "ends", func() time.Time { return time.Time{} })
	left := ui.Local(root, "left", func() time.Duration { return total })
	now := c.Now()
	if *running {
		// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
		*left = max(ends.Sub(now), 0)
		if *left == 0 {
			*running = false
			sound.Play(sound.Warning)
			root.SetChanged()
			kit.Log("Countdown", "done")
		} else {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(min(*left, *left%time.Second+time.Millisecond))
		}
	}
	return root.Children(func() {
		ring(float32(*left)/float32(total), style.Palette.Accent, func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(1.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(clock(*left)).Style(style.FontSize(t.Rem(1.75)), style.FontWeight(600))
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Gap(t.Space(2))).Children(func() {
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if *running {
				// TODO(mygo 1.0): this handler changes *running, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				button.Outline(o.Pause).OnClick(func() {
					*running = false
					root.SetChanged()
					kit.Log("Countdown", "paused")
				})
			} else if button.Solid(o.Start).Disabled(*left == 0).Clicked() {
				*ends, *running = now.Add(*left), true
				root.SetChanged()
				kit.Log("Countdown", "started")
			}
			button.Ghost(o.Reset).Disabled(*left == total).OnClick(func() {
				*left, *running = total, false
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

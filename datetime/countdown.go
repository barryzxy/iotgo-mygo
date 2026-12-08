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
	root := ui.Column().Style(style.AlignSelf(style.Start), style.Align(style.Center), style.Gap(t.Space(3)))
	running := ui.NewSignal(false)
	ends := ui.NewSignal(time.Time{})
	left := ui.NewSignal(total)
	now := c.Now()
	if *running {
		*left = max(ends.Sub(now), 0)
		if *left == 0 {
			*running = false
			sound.Play(sound.Warning)
			root.SetChanged()
			kit.Log("Countdown", "done")
		} else {
			c.After(min(*left, *left%time.Second+time.Millisecond))
		}
	}
	return root.Children(func() {
		ring(float32(*left)/float32(total), style.Palette.Accent, func() {
			kit.Numeric(clock(*left)).Style(style.FontSize(t.Rem(1.75)), style.FontWeight(600))
		})
		ui.Row().Style(style.Gap(t.Space(2))).Children(func() {
			if *running {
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

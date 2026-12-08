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
	t := c.Theme()
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(3)), s.MinWidth(t.Space(64)))
	running := ui.NewSignal(false)
	from := ui.NewSignal(time.Time{})
	banked := ui.NewSignal(0)
	laps := ui.NewSignal(nil)
	now := c.Now()
	elapsed := *banked
	if *running {
		elapsed += now.Sub(*from)
		c.AnimationFrame()
	}
	return root.Children(func() {
		kit.Numeric(stopwatch(elapsed)).Style(s.FontSize(t.Rem(2.25)), s.FontWeight(600))
		ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
			toggle := o.Start
			if *running {
				toggle = o.Stop
			}
			act(toggle, true).OnClick(func() {
				if *running {
					*banked, *running = elapsed, false
				} else {
					*from, *running = now, true
				}
				sound.Play(sound.Tick)
				root.SetChanged()
				kit.Log("Stopwatch", "running", "on", *running)
			})
			act(fmt.Sprintf(o.Lap, len(*laps)+1), false).Disabled(!*running).OnClick(func() {
				*laps = append(*laps, elapsed)
				sound.Play(sound.Tick)
				root.SetChanged()
				kit.Log("Stopwatch", "lap", "count", len(*laps))
			})
			act(o.Reset, false).Disabled(*running || elapsed == 0).OnClick(func() {
				*banked, *laps = 0, nil
				sound.Play(sound.Tick)
				root.SetChanged()
				kit.Log("Stopwatch", "reset")
			})
		})
		for i := len(*laps) - 1; i >= 0; i-- {
			split := (*laps)[i]
			if i > 0 {
				split -= (*laps)[i-1]
			}
			ui.Row().Key(i).Style(s.Width(s.Fill)).Transition(ui.ElementTransition{Enter: &ui.Motion{Y: -t.Space(2)}}).Children(func() {
				kit.Muted(fmt.Sprintf(o.Lap, i+1)).Style(s.Grow(1))
				ui.Text(stopwatch(split))
			})
		}
	})
}

// stopwatch writes d as minutes, seconds and hundredths.
func stopwatch(d time.Duration) string {
	cs := d.Milliseconds() / 10
	return fmt.Sprintf("%02d:%02d.%02d", cs/6000, cs/100%60, cs%100)
}

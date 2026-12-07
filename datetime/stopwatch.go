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
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .MinWidth(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(3)), s.MinWidth(t.Space(64)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	running := ui.Local(root, "running", func() bool { return false })
	from := ui.Local(root, "from", func() time.Time { return time.Time{} })
	banked := ui.Local(root, "banked", func() time.Duration { return 0 })
	laps := ui.Local(root, "laps", func() []time.Duration { return nil })
	now := c.Now()
	elapsed := *banked
	if *running {
		elapsed += now.Sub(*from)
		// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
		c.AnimationFrame()
	}
	return root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(2.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(stopwatch(elapsed)).Style(s.FontSize(t.Rem(2.25)), s.FontWeight(600))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
			toggle := o.Start
			if *running {
				toggle = o.Stop
			}
			// TODO(mygo 1.0): this handler changes *banked, *running, *from, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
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
			// TODO(mygo 1.0): this handler changes *laps, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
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
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i := len(*laps) - 1; i >= 0; i-- {
			split := (*laps)[i]
			if i > 0 {
				split -= (*laps)[i-1]
			}
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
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

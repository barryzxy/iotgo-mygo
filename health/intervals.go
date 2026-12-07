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
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	st := ui.Local(root, "state", fresh)
	now := c.Now()
	for st.running && !now.Before(st.ends) {
		at := st.ends
		switch {
		case st.resting:
			st.round, st.resting, st.ends, st.left = st.round+1, false, at.Add(work), work
		case st.round == rounds:
			st.running, st.done, st.left = false, true, 0
		default:
			st.resting, st.ends, st.left = true, at.Add(rest), rest
		}
		sound.Play(sound.Notify)
		kit.Log("Intervals", "phase", "round", st.round, "resting", st.resting, "done", st.done)
	}
	span := work
	if st.resting {
		span = rest
	}
	var secs int64
	if st.running {
		secs = countdown(st.ends)
	} else {
		secs = int64((st.left + time.Second - 1) / time.Second)
	}
	ink, phase := s.Palette.Danger, o.Work
	switch {
	case st.done:
		ink, phase = s.Palette.Success, o.Done
	case st.resting:
		ink, phase = s.Palette.Success, o.Rest
	}
	root.Children(func() {
		dial(t.Space(40), float32(float64(secs)/span.Seconds()), ink, func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(phase)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(ui.Text(phase).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(ink), s.MaxWidth(t.Space(28)), s.SingleLine(true)), s.Transform{Scale: 0.7}, 0)
				// TODO(mygo 1.0): .FontSize(t.Rem(1.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(clock(secs)).Style(s.Font("monospace"), s.FontSize(t.Rem(1.7)), s.FontWeight(s.Bold), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
		finished := st.round - 1
		if st.done {
			finished = rounds
		}
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(fmt.Sprintf(o.Round, st.round, rounds)).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true))
			meter(float32(finished)/float32(rounds), s.Palette.Success)
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			word, mark := o.Start, "play"
			if st.running {
				word, mark = o.Pause, "pause"
			}
			c.Key("run")
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			run = kit.Press(ui.ButtonBase().Label(word).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true)).Disabled(st.done))
			run.Background(run.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(run.Hovered())), ui.Snappy)).TextColor(s.Palette.AccentText)
			run.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph(mark, 16)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(word).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			if run.Clicked() && !st.done {
				if st.running {
					st.left, st.running = st.ends.Sub(now), false
				} else {
					st.ends, st.running = now.Add(st.left), true
				}
				sound.Play(sound.Tap)
				kit.Log("Intervals", "toggled", "running", st.running)
			}
			c.Key("reset")
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			reset = kit.Press(ui.ButtonBase().Label(o.Reset).Style(s.Padding(t.Space(2), t.Space(4)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.NoShrink(true)))
			reset.Background(reset.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(reset.Hovered())), ui.Snappy))
			reset.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph("rotate-ccw", 14)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Reset).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			if reset.Clicked() {
				*st = fresh()
				sound.Play(sound.Tick)
				kit.Log("Intervals", "reset")
			}
		})
	})
	return root, run, reset
}

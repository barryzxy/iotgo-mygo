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

type timerState struct {
	rest, running bool
	ends          time.Time
	left          time.Duration
}

// StudyTimer runs focus and break, counting sessions; cue Notify.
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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	st := ui.Local(root, "state", func() timerState { return timerState{left: o.Focus} })
	now := c.Now()
	// next ends the phase; a focus counts only when finished.
	next := func(finished bool, at time.Time) {
		if st.rest {
			*st = timerState{left: o.Focus}
			return
		}
		if finished && *sessions < math.MaxInt {
			*sessions++
			root.SetChanged()
		}
		*st = timerState{rest: true, running: st.running, ends: at.Add(o.Rest), left: o.Rest}
	}
	for st.running && !now.Before(st.ends) {
		next(true, st.ends)
		sound.Play(sound.Notify)
		kit.Log("StudyTimer", "phase", "rest", st.rest, "sessions", *sessions)
	}
	span := o.Focus
	if st.rest {
		span = o.Rest
	}
	var secs int64
	if st.running {
		secs = countdown(st.ends)
	} else {
		secs = int64((st.left + time.Second - 1) / time.Second)
	}
	share := float32(float64(secs) / span.Seconds())
	ink, phase, mark := s.Palette.Accent, o.Working, "brain"
	if st.rest {
		ink, phase, mark = s.Palette.Success, o.Resting, "coffee"
	}
	root.Children(func() {
		dial(t.Space(40), share, ink, func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(st.rest)
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(ink)).Children(func() {
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(glyph(mark, 14), s.Transform{Scale: 0.5}, 0)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(26)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(phase).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.MaxWidth(t.Space(26)), s.SingleLine(true))
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(1.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(clock(secs)).Style(s.Font("monospace"), s.FontSize(t.Rem(1.7)), s.FontWeight(s.Bold), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
			for i := range o.Goal {
				on := i < *sessions
				c.Key(i)
				d := ui.Box().Size(t.Space(2.5), t.Space(2.5)).Style(s.NoShrink(true), s.Radius(999))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				d.Background(d.AnimateColor("bg", t.SurfaceHover.Mix(t.Accent, unit(on)), ui.Snappy))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				k := d.AnimateTo("pop", 1+0.4*unit(on), ui.Bouncy)
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				d.Scale(k, k)
			}
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(fmt.Sprintf(o.Count, min(*sessions, o.Goal), o.Goal)).Style(s.FontSize(t.Rem(0.76)), s.NoShrink(true))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			word, glyphName := o.Start, "play"
			if st.running {
				word, glyphName = o.Pause, "pause"
			}
			c.Key("run")
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			run = kit.Press(ui.ButtonBase().Label(word).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true)))
			run.Background(run.AnimateColor("bg", ink.Mix(t.AccentHover, 0.3*unit(run.Hovered())), ui.Snappy)).TextColor(s.Palette.AccentText)
			run.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph(glyphName, 16)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(word).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			if run.Clicked() {
				if st.running {
					st.left, st.running = st.ends.Sub(now), false
				} else {
					st.ends, st.running = now.Add(st.left), true
				}
				sound.Play(sound.Tap)
				kit.Log("StudyTimer", "toggled", "running", st.running)
			}
			c.Key("skip")
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			skip = kit.Press(ui.ButtonBase().Label(o.Skip).Style(s.Padding(t.Space(2), t.Space(4)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.NoShrink(true)))
			skip.Background(skip.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(skip.Hovered())), ui.Snappy))
			skip.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph("skip-forward", 14)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Skip).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			if skip.Clicked() {
				next(false, now)
				sound.Play(sound.Tick)
				kit.Log("StudyTimer", "skipped", "rest", st.rest)
			}
		})
	})
	return root, run, skip
}

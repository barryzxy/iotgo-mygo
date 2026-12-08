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
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	st := ui.NewSignal(timerState{left: o.Focus})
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
			ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(ink)).Children(func() {
					kit.Arrive(glyph(mark, 14), s.Transform{Scale: 0.5}, 0)
					ui.Text(phase).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.MaxWidth(t.Space(26)), s.SingleLine(true))
				}).Key(st.rest)
				kit.Numeric(clock(secs)).Style(s.Font("monospace"), s.FontSize(t.Rem(1.7)), s.FontWeight(s.Bold), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
		ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
			for i := range o.Goal {
				on := i < *sessions
				d := ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.NoShrink(true), s.Radius(999)).Key(i)
				d.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.SurfaceHover.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
				k := d.AnimateTo("pop", 1+0.4*unit(on), ui.Bouncy)
				d.Style(s.ScaleX(k), s.ScaleY(k))
			}
		})
		kit.Muted(fmt.Sprintf(o.Count, min(*sessions, o.Goal), o.Goal)).Style(s.FontSize(t.Rem(0.76)), s.NoShrink(true))
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			word, glyphName := o.Start, "play"
			if st.running {
				word, glyphName = o.Pause, "pause"
			}
			run = kit.Press(ui.ButtonBase().Label(word).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true))).Key("run")
			run.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Mix(t.AccentHover, 0.3*unit(run.Hovered())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
			run.Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph(glyphName, 16)
					ui.Text(word).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			run.OnClick(func() {
				if st.running {
					st.left, st.running = st.ends.Sub(now), false
				} else {
					st.ends, st.running = now.Add(st.left), true
				}
				sound.Play(sound.Tap)
				kit.Log("StudyTimer", "toggled", "running", st.running)
			})
			skip = kit.Press(ui.ButtonBase().Label(o.Skip).Style(s.Padding(t.Space(2), t.Space(4)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.NoShrink(true))).Key("skip")
			skip.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(skip.Hovered())) }, ui.Snappy).Get))
			skip.Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph("skip-forward", 14)
					ui.Text(o.Skip).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			skip.OnClick(func() {
				next(false, now)
				sound.Play(sound.Tick)
				kit.Log("StudyTimer", "skipped", "rest", st.rest)
			})
		})
	})
	return root, run, skip
}

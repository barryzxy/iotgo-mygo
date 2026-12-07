package media

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Take is a Recorder's state.
type Take uint8

const (
	Idle Take = iota
	Recording
	Paused
	takeCount
)

// RecorderOptions tune a Recorder.
type RecorderOptions struct {
	Record, Pause, Resume, Stop string
}

// Recorder records, pauses and stops with level and time.
func Recorder(label string, state *Take, level float64, o RecorderOptions) ui.Element {
	c := ui.Current()
	if label == "" || state == nil || *state >= takeCount || !(level >= 0 && level <= 1) {
		panic(fmt.Sprintf("media: Recorder %q needs a label, a known state and a level from 0 to 1", label))
	}
	def(&o.Record, "Record")
	def(&o.Pause, "Pause")
	def(&o.Resume, "Resume")
	def(&o.Stop, "Stop")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Label(label)
	now := c.Now()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	banked := ui.Local(root, "banked", func() time.Duration { return 0 })
	since := ui.Local(root, "since", func() time.Time { return now })
	seen := ui.Local(root, "seen", func() Take { return Idle })
	var dot, meter, main, stop ui.Element
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			dot = ui.Box().Style(s.Width(t.Space(3)), s.Height(t.Space(3))).Style(s.Radius(999), s.Background(s.Palette.Danger))
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			meter = ui.Row().Style(s.Grow(1), s.Align(s.Center), s.Gap(t.Space(3)))
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
			main = kit.Press(ui.ButtonBase().Style(s.Width(t.Space(11)), s.Height(t.Space(11))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
			stop = kit.Press(ui.ButtonBase().Label(o.Stop).Tooltip(o.Stop).Style(s.Width(t.Space(11)), s.Height(t.Space(11))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border)))
		})
	})
	act := func(to Take, event string) {
		*state = to
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Recorder", event)
	}
	switch {
	case main.Clicked() && *state == Recording:
		act(Paused, "paused")
	case main.Clicked():
		act(Recording, "recording")
	case stop.Clicked() && *state != Idle:
		act(Idle, "stopped")
	}
	if *state != *seen {
		if *seen == Recording {
			*banked += now.Sub(*since)
		}
		if *state == Recording {
			*since = now
		}
		if *state == Idle {
			// TODO(mygo 1.0): .Seconds is not in 1.0: see docs/ui/migration.md
			kit.Log("Recorder", "length", "seconds", banked.Seconds())
			*banked = 0
		}
		*seen = *state
	}
	took := *banked
	on := *state == Recording
	if on {
		took += now.Sub(*since)
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(time.Second - took%time.Second)
	}
	glow := float32(0.3)
	if on {
		glow = 0.4 + 0.6*float32(math.Abs(math.Sin(math.Pi*float64(dot.Loop("pulse", 1200*time.Millisecond, ui.Linear)))))
	}
	dot.Style(ui.LiveOpacity(dot.AnimateTo("glow", glow, ui.Snappy)))
	meter.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(clock(took)).Style(s.FontSize(t.Rem(1.4)), s.FontWeight(s.Bold))
		feedback.LevelMeter(label, level*float64(unit(on))).Style(s.Grow(1))
	})
	name, glyph, fg, bg := o.Record, "circle", s.Palette.Danger, s.Palette.Danger.Alpha(0.12)
	switch *state {
	case Recording:
		name, glyph, fg, bg = o.Pause, "pause", s.Palette.Text, s.Palette.SurfaceHover
	case Paused:
		name = o.Resume
	}
	// TODO(mygo 1.0): .TextColor(main.AnimateColor("fg", fg, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(main.AnimateColor("bg", bg, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	main.Label(name).Tooltip(name).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get), s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).
		Children(func() {
			ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		})
	stop.Disabled(*state == Idle).Children(func() { ui.Icon(icon.Must("square")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
	return root
}

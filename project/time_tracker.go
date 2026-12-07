package project

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimeTrackerOptions are the tracker labels; Task names the work.
type TimeTrackerOptions struct{ Start, Stop, Task, Running, Paused string }

// TimeTracker starts and stops with total; cue Toggle.
func TimeTracker(running *bool, total *time.Duration, o TimeTrackerOptions) ui.Element {
	c := ui.Current()
	if running == nil || total == nil || *total < 0 {
		panic("project: TimeTracker needs state")
	}
	def(&o.Start, "Start")
	def(&o.Stop, "Stop")
	def(&o.Task, "Time tracked")
	def(&o.Running, "Running")
	def(&o.Paused, "Paused")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	started := ui.Local(root, "started", func() time.Time { return time.Time{} })
	wasRunning := ui.Local(root, "wasRunning", func() bool { return *running })
	if *running != *wasRunning {
		if *running {
			*started = c.Now()
		}
		*wasRunning = *running
	}
	if *running && (*started).IsZero() {
		*started = c.Now()
	}
	// Seconds add without overflow; Durations near the limit would not.
	secs := int64(*total / time.Second)
	if *running {
		elapsed := c.Now().Sub(*started)
		frac := *total%time.Second + elapsed%time.Second
		secs += int64(elapsed/time.Second) + int64(frac/time.Second)
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(time.Second - frac%time.Second)
	}
	ink := t.TextMuted.Mix(t.Success, unit(*running))
	root.Children(func() {
		// TODO(mygo 1.0): .Background(root.AnimateColor("tile", ink.Alpha(0.14), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(root.AnimateColor("tint", ink, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		ui.Box().Size(t.Space(10), t.Space(10)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(root.AnimateColor("tile", ink.Alpha(0.14), ui.Snappy)), s.TextColor(root.AnimateColor("tint", ink, ui.Snappy))).
			Children(func() { glyph("timer", 18) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Task).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				state := o.Paused
				if *running {
					state = o.Running
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(*running)
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(tag(state, ink), s.Transform{Scale: 0.8}, 0)
			})
			// TODO(mygo 1.0): .FontSize(t.Rem(1.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("%d:%02d:%02d", secs/3600, secs/60%60, secs%60).Style(s.Font("monospace"), s.FontSize(t.Rem(1.4)), s.FontWeight(s.Bold))
		})
		name, icon, fill := o.Start, "play", s.Palette.Accent
		if *running {
			name, icon, fill = o.Stop, "square", s.Palette.Danger
		}
		c.Key("toggle")
		b := kit.Press(ui.ButtonBase().Label(name).Size(t.Space(10), t.Space(10)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.TextColor(s.Palette.AccentText)))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", fill.Mix(t.Text, 0.12*unit(b.Hovered())), ui.Snappy))
		b.Children(func() {
			c.Key(icon)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(glyph(icon, 16), s.Transform{Scale: 0.5, Rotate: -45}, 0)
		})
		// TODO(mygo 1.0): this handler changes *total, *running, *started, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			if *running {
				elapsed := c.Now().Sub(*started)
				if elapsed > time.Duration(math.MaxInt64)-*total {
					panic("project: TimeTracker total overflow")
				}
				*total += elapsed
				*running = false
			} else {
				*started = c.Now()
				*running = true
			}
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("TimeTracker", "toggled", "running", *running)
		})
	})
	return root
}

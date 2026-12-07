package agent

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StopButtonOptions tune a StopButton.
type StopButtonOptions struct {
	Label string
}

// StopButton is a square stop that pulses while running.
func StopButton(running bool, o StopButtonOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "Stop")
	t := c.Theme()
	side := t.Space(10)
	root := kit.Press(ui.ButtonBase().Label(o.Label).Tooltip(o.Label).Style(style.Width(side), style.Height(side)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999)).
		Disabled(!running))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	on := root.AnimateTo("on", unit(running), ui.Snappy)
	beat := float32(0)
	if running {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		beat = float32(math.Sin(2 * math.Pi * float64(root.Loop("pulse", 1200*time.Millisecond, ui.Linear))))
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	root.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.SurfaceHover.Mix(t.Text.Mix(t.Danger, unit(root.Hovered())), on) }, ui.Snappy).Get))
	root.Children(func() {
		sq := t.Space(3.5)
		s := 1 + 0.12*beat
		// TODO(mygo 1.0): .Radius(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(t.Background.Mix(t.TextMuted, 1-on)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		ui.Box().Style(style.Width(sq), style.Height(sq)).Style(style.Radius(t.Space(0.75)), style.Background(t.Background.Mix(t.TextMuted, 1-on))).Style(style.ScaleX(s), style.ScaleY(s))
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	root.OnClick(func() {
		if running {
			root.SetChanged()
			sound.Play(sound.Close)
			kit.Log("StopButton", "stopped")
		}
	})
	return root
}

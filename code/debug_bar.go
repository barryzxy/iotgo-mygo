package code

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DebugBarOptions name the five actions and two states.
type DebugBarOptions struct {
	Continue, Over, Into, Out, Stop string
	Paused, Running                 string
}

// DebugBar has a status pill and five debugger actions.
func DebugBar(running bool, o DebugBarOptions) (root, cont, over, into, out, stop ui.Element) {
	c := ui.Current()
	def(&o.Continue, "Continue")
	def(&o.Over, "Step over")
	def(&o.Into, "Step in")
	def(&o.Out, "Step out")
	def(&o.Stop, "Stop")
	def(&o.Paused, "Paused")
	def(&o.Running, "Running")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1.5)), s.Radius(999), s.Background(s.Palette.
		Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)})).FocusGroup(ui.Horizontal).
		Role(ui.RoleToolbar).Label("Debug")
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: -t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .TextColor(s.Palette.TextMuted.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Icon(icon.Must("grip-vertical")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
		status, ink := o.Paused, s.Palette.Warning
		if running {
			status, ink = o.Running, s.Palette.Success
		}
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		pill := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		pill.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.12) }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get))
		pill.Children(func() {
			dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999), s.Background(ink))
			if running {
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
				ph := dot.Loop("pulse", 1200*time.Millisecond, ui.EaseInOut)
				// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
				dot.Style(ui.LiveOpacity(0.4 + 0.6*float32(1-2*abs(ph-0.5))))
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(status).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
		})
		// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(1), s.Height(t.Space(5))).Style(s.Margin(0, t.Space(1)), s.Background(s.Palette.Border))
		cont = round(o.Continue, "play").Disabled(running).Style(s.TextColor(s.Palette.Success))
		over = round(o.Over, "redo-dot").Disabled(running)
		into = round(o.Into, "arrow-down-to-dot").Disabled(running)
		out = round(o.Out, "arrow-up-from-dot").Disabled(running)
		stop = round(o.Stop, "square").Style(s.TextColor(s.Palette.Danger))
	})
	act := func(btn ui.Element, event string, enabled bool) {
		btn.OnClick(func() {
			if enabled {
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("DebugBar", event)
			}
		})
	}
	act(cont, "continue", !running)
	act(over, "over", !running)
	act(into, "into", !running)
	act(out, "out", !running)
	act(stop, "stop", true)
	return root, cont, over, into, out, stop
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

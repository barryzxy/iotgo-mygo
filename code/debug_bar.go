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
	t := ui.Untrack(c.Theme)
	root = ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1.5)), s.Radius(999), s.Background(s.Palette.
		Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)})).FocusGroup(ui.Horizontal).
		Role(ui.RoleToolbar).Label("Debug")
	kit.Arrive(root, s.Transform{Y: -t.Space(2)}, 0)
	root.Children(func() {
		ui.Icon(icon.Must("grip-vertical")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx), s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
		status, ink := o.Paused, s.Palette.Warning
		if running {
			status, ink = o.Running, s.Palette.Success
		}
		pill := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999))
		pill.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.12) }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get))
		pill.Children(func() {
			dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2)), s.Radius(999), s.Background(ink))
			if running {
				// 呼吸是常驻动画：Loop 建一次，不透明度函数读它。
				ph := ui.Loop(1200*time.Millisecond, ui.EaseInOut)
				dot.Style(ui.LiveOpacity(func() float32 { return 0.4 + 0.6*float32(1-2*abs(ph.Get()-0.5)) }))
			}
			ui.Text(status).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
		})
		ui.Box().Style(s.Width(1), s.Height(t.Space(5)), s.Margin(0, t.Space(1)), s.Background(s.Palette.Border))
		cont = round(o.Continue, "play").Disabled(running).Style(s.TextColor(s.Palette.Success))
		over = round(o.Over, "redo-dot").Disabled(running)
		into = round(o.Into, "arrow-down-to-dot").Disabled(running)
		out = round(o.Out, "arrow-up-from-dot").Disabled(running)
		stop = round(o.Stop, "square").Style(s.TextColor(s.Palette.Danger))
	})
	act := func(btn ui.Element, event string, enabled bool) {
		btn.OnClick(func() {
			if enabled {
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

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
func StopButton(running func() bool, o StopButtonOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "Stop")
	t := ui.Untrack(c.Theme)
	side := t.Space(10)
	pulse := ui.Loop(1200*time.Millisecond, ui.Linear)
	extGen(running)
	root := kit.Press(ui.ButtonBase().Label(o.Label).Tooltip(o.Label).Style(style.Width(side), style.Height(side)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999)).Disabled(func() bool { return !running() }))
	rootHot := wireHover(root)
	on := ui.AnimateTo(func() float32 { return unit(running()) }, ui.Snappy)
	root.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return t.SurfaceHover.Mix(t.Text.Mix(t.Danger, unit(rootHot.Get())), on.Get())
	}, ui.Snappy).Get))
	root.Children(func() {
		sq := t.Space(3.5)
		ui.Box().Draw(func(p *ui.Painter, r ui.Rect) { p.RepaintNext() }).Style(style.Width(sq), style.Height(sq)).Style(style.Radius(t.Space(0.75)), style.Background(func() style.Color { return t.Background.Mix(t.TextMuted, 1-on.Get()) })).Style(style.ScaleX(func() float32 {
			if !running() {
				return 1
			}
			return 1 + 0.12*float32(math.Sin(2*math.Pi*float64(pulse.Get())))
		}), style.ScaleY(func() float32 {
			if !running() {
				return 1
			}
			return 1 + 0.12*float32(math.Sin(2*math.Pi*float64(pulse.Get())))
		}))
	})
	root.OnClick(func() {
		if running() {
			root.SetChanged()
			sound.Play(sound.Close)
			kit.Log("StopButton", "stopped")
		}
	})
	return root
}

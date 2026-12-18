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

// StopButton 是一颗方形停止键，运行中会脉动。
func StopButton(running func() bool, o StopButtonOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "Stop")
	t := ui.Untrack(c.Theme)
	side := t.Space(10)
	pulse := ui.Loop(1200*time.Millisecond, ui.Linear)
	gen := extGen(running)
	// 轮询只推进信号，属性还得读它才能跟上宿主的运行状态；点击仍只发停止请求。
	isRunning := func() bool {
		gen.Get()
		return running()
	}
	root := kit.Press(ui.ButtonBase().Label(o.Label).Tooltip(o.Label).Style(style.Width(side), style.Height(side)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999)).Disabled(func() bool { return !isRunning() }))
	rootHot := wireHover(root)
	on := ui.AnimateTo(func() float32 { return unit(isRunning()) }, ui.Snappy)
	root.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return t.SurfaceHover.Mix(t.Text.Mix(t.Danger, unit(rootHot.Get())), on.Get())
	}, ui.Snappy).Get))
	root.Children(func() {
		sq := t.Space(3.5)
		ui.Box().Draw(func(p *ui.Painter, r ui.Rect) { p.RepaintNext() }).Style(style.Width(sq), style.Height(sq)).Style(style.Radius(t.Space(0.75)), style.Background(func() style.Color { return t.Background.Mix(t.TextMuted, 1-on.Get()) })).Style(style.ScaleX(func() float32 {
			if !isRunning() {
				return 1
			}
			return 1 + 0.12*float32(math.Sin(2*math.Pi*float64(pulse.Get())))
		}), style.ScaleY(func() float32 {
			if !isRunning() {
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

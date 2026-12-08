package desktop

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TrafficLightsOptions name the three buttons.
type TrafficLightsOptions struct{ Close, Minimize, Zoom string }

// TrafficLights close, minimize and zoom; cue Tap.
func TrafficLights(o TrafficLightsOptions) (root, close, minimize, zoom ui.Element) {
	def(&o.Close, "Close")
	def(&o.Minimize, "Minimize")
	def(&o.Zoom, "Zoom")
	t := theme()
	root = ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleToolbar)
	kit.Arrive(root, s.Transform{Scale: 0.8}, 0)
	root.Children(func() {
		light := func(label, mark string, ink s.Color) ui.Element {
			b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(t.Space(3.5)), s.Height(t.Space(3.5))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
			bHot := kit.Hover(b)
			// 悬停只画、不读：颜色与不透明度都留给绘制期从 bHot 取。
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Mix(t.Text, 0.12*unit(bHot.Get())) }, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(ink.Mix(t.Text, 0.2)))
			b.Children(func() {
				glyph(mark, t.Space(2.5)).Style(s.TextColor(t.Text.Alpha(0.7)), s.Opacity(ui.AnimateTo(func() float32 { return unit(bHot.Get()) }, ui.Snappy).Get))
			})
			b.OnClick(func() {
				sound.Play(sound.Tap)
				kit.Log("TrafficLights", "pressed", "button", label)
			})
			return b
		}
		close = light(o.Close, "x", t.Danger)
		minimize = light(o.Minimize, "minus", t.Warning)
		zoom = light(o.Zoom, "maximize-2", t.Success)
	})
	return root, close, minimize, zoom
}

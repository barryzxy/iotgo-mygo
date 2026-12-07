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
	c := ui.Current()
	def(&o.Close, "Close")
	def(&o.Minimize, "Minimize")
	def(&o.Zoom, "Zoom")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleToolbar)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.8}, 0)
	root.Children(func() {
		light := func(label, mark string, ink s.Color) ui.Element {
			b := kit.Press(ui.ButtonBase().Label(label).Size(t.Space(3.5), t.Space(3.5)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
			hover := b.AnimateTo("hover", unit(b.Hovered()), ui.Snappy)
			b.Background(ink.Mix(t.Text, 0.12*hover)).Border(1, ink.Mix(t.Text, 0.2))
			b.Children(func() {
				// TODO(mygo 1.0): .TextColor(s.Palette.Text.Alpha(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Opacity(hover) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				glyph(mark, t.Space(2.5)).Style(s.TextColor(s.Palette.Text.Alpha(0.7)), s.Opacity(hover))
			})
			if b.Clicked() {
				sound.Play(sound.Tap)
				kit.Log("TrafficLights", "pressed", "button", label)
			}
			return b
		}
		close = light(o.Close, "x", s.Palette.Danger)
		minimize = light(o.Minimize, "minus", s.Palette.Warning)
		zoom = light(o.Zoom, "maximize-2", s.Palette.Success)
	})
	return root, close, minimize, zoom
}

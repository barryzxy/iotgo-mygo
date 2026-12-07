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
			b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(t.Space(3.5)), s.Height(t.Space(3.5))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			hover := b.AnimateTo("hover", unit(b.Hovered()), ui.Snappy)
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			b.Style(s.Background(ink.Mix(t.Text, 0.12*hover))).Style(s.BorderWidth(1), s.BorderColor(ink.Mix(t.Text, 0.2)))
			b.Children(func() {
				// TODO(mygo 1.0): .TextColor(s.Palette.Text.Alpha(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Opacity(hover) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				glyph(mark, t.Space(2.5)).Style(s.TextColor(s.Palette.Text.Alpha(0.7)), s.Opacity(hover))
			})
			b.OnClick(func() {
				sound.Play(sound.Tap)
				kit.Log("TrafficLights", "pressed", "button", label)
			})
			return b
		}
		close = light(o.Close, "x", s.Palette.Danger)
		minimize = light(o.Minimize, "minus", s.Palette.Warning)
		zoom = light(o.Zoom, "maximize-2", s.Palette.Success)
	})
	return root, close, minimize, zoom
}

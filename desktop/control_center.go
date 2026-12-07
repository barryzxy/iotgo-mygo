package desktop

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Controls are the quick settings ControlCenter edits.
type Controls struct {
	Wifi, Bluetooth, Focus, Dark bool
	Volume, Brightness           float64
}

// ControlCenterOptions name the four toggles, the sliders and states.
type ControlCenterOptions struct {
	Toggles                     [4]string
	Volume, Brightness, On, Off string
}

// ControlCenter has quick toggles and sliders; cue Toggle.
func ControlCenter(s *Controls, o ControlCenterOptions) ui.Element {
	c := ui.Current()
	for i, d := range [4]string{"Wi-Fi", "Bluetooth", "Focus", "Dark mode"} {
		def(&o.Toggles[i], d)
	}
	def(&o.Volume, "Sound")
	def(&o.Brightness, "Display")
	def(&o.On, "On")
	def(&o.Off, "Off")
	if s == nil {
		panic("desktop: ControlCenter needs controls")
	}
	share("ControlCenter", o.Volume, float32(s.Volume))
	share("ControlCenter", o.Brightness, float32(s.Brightness))
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Padding(t.Space(3)), style.Radius(t.Radius*2), style.Background(style.Palette.SurfaceHover), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border), style.Shadow(style.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.12)})).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, style.Transform{Scale: 0.96}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Box().Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(2)))
		grid.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, p := range [4]*bool{&s.Wifi, &s.Bluetooth, &s.Focus, &s.Dark} {
				mark := [4]string{"wifi", "bluetooth", "moon", "sun-medium"}[i]
				on := *p
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(o.Toggles[i]).Role(ui.RoleSwitch).Checked(on).Style(style.Padding(t.Space(2)), style.Radius(t.Radius*1.5), style.MinWidth(0)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.Border, 0.4*unit(b.Hovered())), ui.Snappy))
				kit.Stagger(grid, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
						dot := ui.Box().Size(t.Space(8), t.Space(8)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						dot.Background(dot.AnimateColor("dot", t.SurfaceHover.Mix(t.Accent, unit(on)), ui.Snappy))
						dot.Children(func() {
							// TODO(mygo 1.0): .TextColor(dot.AnimateColor("ink", t.TextMuted.Mix(t.AccentText, unit(on)), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							glyph(mark, 16).Style(style.TextColor(dot.AnimateColor("ink", t.TextMuted.Mix(t.AccentText, unit(on)), ui.Snappy)))
						})
						ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(o.Toggles[i]).Style(style.FontSize(t.Rem(0.78)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
							state := o.Off
							if on {
								state = o.On
							}
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(state).Style(style.FontSize(t.Rem(0.7)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true)).ContentTransition(ui.ContentTransition{})
						})
					})
				})
				// TODO(mygo 1.0): this handler changes *p, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*p = !on
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("ControlCenter", "toggled", "index", i, "on", !on)
				})
			}
		})
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, v := range [2]*float64{&s.Volume, &s.Brightness} {
			label, low, high := o.Volume, "volume-x", "volume-2"
			if i == 1 {
				label, low, high = o.Brightness, "sun", "sun-medium"
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Padding(t.Space(2.5), t.Space(3)), style.Radius(t.Radius*1.5), style.Background(style.Palette.Background)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(label).Style(style.FontSize(t.Rem(0.72)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
					glyph(low, 14).Style(style.TextColor(style.Palette.TextMuted))
					sl := ui.Slider(v, 0, 1).Step(0.01).Label(label).Style(style.Grow(1), style.MinWidth(0))
					// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
					if sl.Changed() {
						root.SetChanged()
						sound.Play(sound.Tick)
						kit.Log("ControlCenter", "slid", "index", i, "percent", int(math.Round(*v*100)))
					}
					glyph(high, 14).Style(style.TextColor(style.Palette.TextMuted))
				})
			})
		}
	})
	return root
}

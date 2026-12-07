package media

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VolumeOptions tune a Volume.
type VolumeOptions struct {
	Mute, Unmute string
}

// Volume is a mute speaker and a 0–100 slider.
func Volume(label string, level *float64, o VolumeOptions) ui.Element {
	c := ui.Current()
	def(&o.Mute, "Mute")
	def(&o.Unmute, "Unmute")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	keep := ui.Local(root, "keep", func() float64 { return 50 })
	return root.Children(func() {
		b := kit.Press(ui.ButtonBase().Style(style.Width(t.Space(9)), style.Height(t.Space(9))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999)))
		s := choice.ValueSlider(label, level, 0, 100, choice.ValueSliderOptions{Step: 1, Format: "%.0f%%"}).Style(style.Grow(1))
		// TODO(mygo 1.0): this handler changes *keep, *level, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			if *level > 0 {
				*keep, *level = *level, 0
			} else {
				*level = *keep
			}
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("Volume", "muted", "on", *level == 0)
		})
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		s.OnChange(func() {
			root.SetChanged()
		})
		name, glyph := o.Mute, "volume-2"
		switch {
		case *level == 0:
			name, glyph = o.Unmute, "volume-x"
		case *level < 34:
			glyph = "volume"
		case *level < 67:
			glyph = "volume-1"
		}
		// TODO(mygo 1.0): .Background(b.AnimateColor("bg", style.Palette.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Label(name).Tooltip(name).Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get)).
			Children(func() {
				ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			})
	})
}

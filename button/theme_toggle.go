package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThemeToggleOptions tune a ThemeToggle.
type ThemeToggleOptions struct {
	// Label names the action.
	Label string
}

// ThemeToggle swaps sun and moon with a turn.
func ThemeToggle(dark *bool, o ThemeToggleOptions) ui.Element {
	c := ui.Current()
	if dark == nil {
		panic("button: ThemeToggle needs state")
	}
	if o.Label == "" {
		o.Label = "Toggle theme"
	}
	t := c.Theme()
	root := kit.Press(ui.ButtonBase().Label(o.Label).Tooltip(o.Label).Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).
		Checked(*dark))
	root.Children(func() {
		name := "moon"
		if *dark {
			name = "sun"
		}
		glyph := ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		glyph.Style(s.Rotate(ui.AnimateTo(func() float32 { return 180 * unit(*dark) }, ui.Snappy).Get))
	})
	// TODO(mygo 1.0): this handler changes *dark, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*dark = !*dark
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("ThemeToggle", "toggled", "dark", *dark)
	})
	return root
}

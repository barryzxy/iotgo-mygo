package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StarButtonOptions tune a StarButton.
type StarButtonOptions struct {
	// Label names the action.
	Label string
}

// StarButton fills and spins a star when toggled.
func StarButton(on *bool, o StarButtonOptions) ui.Element {
	c := ui.Current()
	if on == nil {
		panic("button: StarButton needs state")
	}
	if o.Label == "" {
		o.Label = "Star"
	}
	t := c.Theme()
	root := kit.Press(ui.ButtonBase().Label(o.Label).Tooltip(o.Label).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Background(s.Palette.
		Surface)).Checked(*on))
	root.Children(func() {
		glyph := icon.Must("star")
		if *on {
			glyph = icon.Filled("star")
		}
		star := ui.Icon(glyph).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		if *on {
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			star.Style(s.TextColor(s.Palette.Warning))
		}
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		star.Style(s.Rotate(ui.AnimateTo(func() float32 { return 180 * unit(*on) }, ui.Snappy).Get)).ContentTransition(ui.ContentTransition{})
	})
	// TODO(mygo 1.0): this handler changes *on, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*on = !*on
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("StarButton", "toggled", "on", *on)
	})
	return root
}

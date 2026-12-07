package color

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorPicker is a color field opening MyGo's picker.
func ColorPicker(label string, value *s.Color) ui.Element {
	c := ui.Current()
	if label == "" || value == nil {
		panic("color: ColorPicker needs a label and a color")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius), s.Background(s.Palette.
		Background)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(b, "open", func() bool { return false })
	from := ui.Local(b, "from", func() s.Color { return *value })
	opened := *open
	edge := s.Palette.Border
	if *open || b.Hovered() {
		edge = s.Palette.Accent
	}
	b.Border(1, b.AnimateColor("edge", edge, ui.Snappy)).Expanded(*open).Children(func() {
		swatch(*value, t.Space(5), t.Space(5))
		kit.Numeric(hexOf(*value)).ContentTransition(ui.ContentTransition{})
		chev := ui.Icon(icon.Must("chevron-down")).Size(theme.IconSizePx, theme.IconSizePx)
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		chev.Rotate(chev.AnimateTo("turn", 180*unit(*open), ui.Snappy))
	})
	if b.Clicked() {
		if *open = !*open; *open {
			*from = *value
		}
	}
	if popover(b, open, value) {
		b.SetChanged()
	}
	if opened && !*open && *value != *from {
		sound.Play(sound.Select)
		kit.Log("ColorPicker", "picked")
	}
	return b
}

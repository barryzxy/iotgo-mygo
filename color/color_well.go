package color

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorWell is a swatch button that opens MyGo's picker.
func ColorWell(label string, value *s.Color) ui.Element {
	c := ui.Current()
	if label == "" || value == nil {
		panic("color: ColorWell needs a label and a color")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.
		Background)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(b, "open", func() bool { return false })
	edge := s.Palette.Border
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if *open || b.Hovered() {
		edge = s.Palette.Accent
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return edge }, ui.Snappy).Get)).Expanded(*open).Children(func() {
		swatch(*value, t.Space(8), t.Space(8))
	})
	// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		if *open = !*open; *open {
			sound.Play(sound.Open)
			kit.Log("ColorWell", "open")
		}
	})
	if popover(b, open, value) {
		b.SetChanged()
	}
	return b
}

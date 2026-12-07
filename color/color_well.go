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
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Size(t.Space(10), t.Space(10)).Style(s.NoShrink(true), s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.
		Background)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(b, "open", func() bool { return false })
	edge := s.Palette.Border
	if *open || b.Hovered() {
		edge = s.Palette.Accent
	}
	b.Border(1, b.AnimateColor("edge", edge, ui.Snappy)).Expanded(*open).Children(func() {
		swatch(*value, t.Space(8), t.Space(8))
	})
	if b.Clicked() {
		if *open = !*open; *open {
			sound.Play(sound.Open)
			kit.Log("ColorWell", "open")
		}
	}
	if popover(b, open, value) {
		b.SetChanged()
	}
	return b
}

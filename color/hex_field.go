package color

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HexFieldOptions tune a HexField.
type HexFieldOptions struct {
	// Invalid shows under text that is no hex color.
	Invalid string
}

// HexField edits a color as hex beside its swatch.
func HexField(label string, value *s.Color, o HexFieldOptions) ui.Element {
	c := ui.Current()
	if label == "" || value == nil {
		panic("color: HexField needs a label and a color")
	}
	def(&o.Invalid, "Use #RGB, #RRGGBB or #RRGGBBAA")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.End))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	text := ui.Local(root, "text", func() string { return hexOf(*value) })
	synced := ui.Local(root, "synced", func() s.Color { return *value })
	if *value != *synced {
		*text, *synced = hexOf(*value), *value
	}
	return root.Children(func() {
		swatch(*value, t.Space(9), t.Space(9))
		bad := ""
		ui.Field(label, func() {
			// TODO(mygo 1.0): .Width(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextInput(text).Style(s.Width(t.Space(36)))
			col, ok := parseHex(*text)
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if !ok {
				bad = o.Invalid
			} else if in.Changed() && col != *value {
				*value, *synced = col, col
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("HexField", "changed")
			}
		}).Error(bad)
	})
}

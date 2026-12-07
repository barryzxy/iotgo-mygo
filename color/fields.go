package color

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// popover shows MyGo's picker for value below anchor.
func popover(anchor ui.Element, open *bool, value *s.Color) (changed bool) {
	ui.Popover(anchor, open, func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		changed = ui.ColorPicker(value).Changed()
	})
	return changed
}

// triple lays out three named number inputs.
func triple(names [3]string, vals *[3]float64, his, steps [3]float64) (changed bool) {
	c := ui.Current()
	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for i := range vals {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(i)
		ui.Field(names[i], func() {
			// TODO(mygo 1.0): ui.NumberInput takes a signal in 1.0, not a pointer: keep vals[i] in a *ui.Signal and pass it
			changed = kit.Changed(ui.NumberInput(&vals[i], 0, his[i], steps[i]), sound.Tick) || changed
		})
	}
	return changed
}

// kept holds numbers until the color changes from outside.
func kept(root ui.Element, value *s.Color, split func(s.Color) [3]float64) (*[3]float64, *s.Color) {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	vals := ui.Local(root, "vals", func() [3]float64 { return split(*value) })
	made := ui.Local(root, "made", func() s.Color { return *value })
	if *value != *made {
		*vals, *made = split(*value), *value
	}
	return vals, made
}

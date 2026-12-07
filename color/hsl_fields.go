package color

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HSLFieldsOptions tune HSLFields.
type HSLFieldsOptions struct {
	// Names label the hue, saturation and lightness inputs.
	Names [3]string
}

// HSLFields edits hue, saturation and lightness; the swatch follows.
func HSLFields(label string, value *style.Color, o HSLFieldsOptions) ui.Element {
	c := ui.Current()
	if label == "" || value == nil {
		panic("color: HSLFields needs a label and a color")
	}
	if o.Names == ([3]string{}) {
		o.Names = [3]string{"H", "S", "L"}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(style.AlignSelf(style.Start), style.Gap(t.Space(2)), style.Align(style.End)).Label(label)
	vals, made := kept(root, value, func(v style.Color) [3]float64 {
		h, s, l := hsl(v)
		return [3]float64{h, s * 100, l * 100}
	})
	return root.Children(func() {
		swatch(*value, t.Space(9), t.Space(9))
		if triple(o.Names, vals, [3]float64{360, 100, 100}, [3]float64{1, 1, 1}) {
			*value = fromHSL(vals[0], vals[1]/100, vals[2]/100, value.A)
			*made = *value
			root.SetChanged()
			kit.Log("HSLFields", "changed")
		}
	})
}

package color

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RGBFieldsOptions tune RGBFields.
type RGBFieldsOptions struct {
	// Names label the red, green and blue inputs.
	Names [3]string
}

// RGBFields edits red, green and blue; the swatch follows.
func RGBFields(label string, value *s.Color, o RGBFieldsOptions) ui.Element {
	c := ui.Current()
	if label == "" || value == nil {
		panic("color: RGBFields needs a label and a color")
	}
	if o.Names == ([3]string{}) {
		o.Names = [3]string{"R", "G", "B"}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.End)).Label(label)
	vals, made := kept(root, value, func(v s.Color) [3]float64 { return [3]float64{float64(v.R), float64(v.G), float64(v.B)} })
	return root.Children(func() {
		swatch(*value, t.Space(9), t.Space(9))
		if triple(o.Names, vals, [3]float64{255, 255, 255}, [3]float64{1, 1, 1}) {
			b := func(v float64) uint8 { return uint8(v + 0.5) }
			// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
			*value = s.Color{R: b(vals[0]), G: b(vals[1]), B: b(vals[2]), A: value.A}
			*made = *value
			root.SetChanged()
			kit.Log("RGBFields", "changed")
		}
	})
}

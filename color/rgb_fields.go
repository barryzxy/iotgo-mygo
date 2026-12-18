package color

import (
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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.End)).Label(label)
	col, changed := tracked(root, value, "RGBFields")
	// 三格是权威：改一格由它们合成颜色，颜色从别处变才回算。
	build := func(v [3]float64) s.Color {
		b := func(x float64) uint8 { return uint8(x + 0.5) }
		return s.RGBA(b(v[0]), b(v[1]), b(v[2]), float32(col.Peek().A)/255)
	}
	vals := kept(col, func(v s.Color) [3]float64 { return [3]float64{float64(v.R), float64(v.G), float64(v.B)} }, build)
	return root.Children(func() {
		swatchOf(col.Get, hexOf(*value), t.Space(9), t.Space(9))
		triple(o.Names, col, vals, [3]float64{255, 255, 255}, [3]float64{1, 1, 1}, build, changed)
	})
}

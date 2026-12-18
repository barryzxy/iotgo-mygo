package color

import (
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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(style.AlignSelf(style.Start), style.Gap(t.Space(2)), style.Align(style.End)).Label(label)
	col, changed := tracked(root, value, "HSLFields")
	// 三格是权威：改一格由它们合成颜色，颜色从别处变才回算。
	build := func(v [3]float64) style.Color {
		return fromHSL(v[0], v[1]/100, v[2]/100, col.Peek().A)
	}
	vals := kept(col, func(v style.Color) [3]float64 {
		h, s, l := hsl(v)
		return [3]float64{h, s * 100, l * 100}
	}, build)
	return root.Children(func() {
		swatchOf(col.Get, hexOf(*value), t.Space(9), t.Space(9))
		triple(o.Names, col, vals, [3]float64{360, 100, 100}, [3]float64{1, 1, 1}, build, changed)
	})
}

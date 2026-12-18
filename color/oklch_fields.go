package color

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OklchFieldsOptions tune OklchFields.
type OklchFieldsOptions struct {
	// Names label the lightness, chroma and hue inputs.
	Names [3]string
	// Gamut notes a color sRGB screens cannot show.
	Gamut string
}

// OklchFields edits lightness, chroma and hue, noting sRGB's edge.
func OklchFields(label string, value *s.Color, o OklchFieldsOptions) ui.Element {
	c := ui.Current()
	if label == "" || value == nil {
		panic("color: OklchFields needs a label and a color")
	}
	if o.Names == ([3]string{}) {
		o.Names = [3]string{"L", "C", "H"}
	}
	def(&o.Gamut, "Outside sRGB; most screens show the nearest color")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5))).Label(label)
	col, changed := tracked(root, value, "OklchFields")
	// 三格是权威：改一格由它们合成颜色，颜色从别处变才回算 —— sRGB 之外的色度
	// 只在数字里活得下来，回算就等于把它夹到边界上，提示也就没了。
	build := func(v [3]float64) s.Color {
		return s.Oklch(float32(v[0]/100), float32(v[1]), float32(v[2])).Alpha(float32(col.Peek().A) / 255)
	}
	vals := kept(col, func(v s.Color) [3]float64 {
		l, ch, h := oklch(v)
		return [3]float64{l * 100, ch, h}
	}, build)
	return root.Children(func() {
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.End)).Children(func() {
			swatchOf(col.Get, hexOf(*value), t.Space(9), t.Space(9))
			triple(o.Names, col, vals, [3]float64{100, 0.4, 360}, [3]float64{1, 0.001, 1}, build, changed)
		})
		// 落在 sRGB 之外才提示：这是绑定，不是建件时算一次的分支。
		ui.Show(func() bool {
			v := vals.Get()
			return !inSRGB(v[0]/100, v[1], v[2])
		}, func() {
			ui.Row().Key("gamut").Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.Warning), kit.Enter).
				Children(func() {
					ui.Icon(icon.Must("triangle-alert")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					ui.Text(o.Gamut).Style(s.FontSize(t.Rem(0.85)))
				})
		})
	})
}

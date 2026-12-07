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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5))).Label(label)
	vals, made := kept(root, value, func(v s.Color) [3]float64 {
		l, ch, h := oklch(v)
		return [3]float64{l * 100, ch, h}
	})
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.End)).Children(func() {
			swatch(*value, t.Space(9), t.Space(9))
			if triple(o.Names, vals, [3]float64{100, 0.4, 360}, [3]float64{1, 0.001, 1}) {
				*value = s.Oklch(float32(vals[0]/100), float32(vals[1]), float32(vals[2])).Alpha(float32(value.A) / 255)
				*made = *value
				root.SetChanged()
				kit.Log("OklchFields", "changed")
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if !inSRGB(vals[0]/100, vals[1], vals[2]) {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			ui.Row().Key("gamut").Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.Warning)).Transition(kit.Enter).Children(func() {
				ui.Icon(icon.Must("triangle-alert")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Gamut).Style(s.FontSize(t.Rem(0.85)))
			})
		}
	})
}

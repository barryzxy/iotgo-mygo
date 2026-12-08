package color

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HarmonyOptions tune a Harmony.
type HarmonyOptions struct {
	// Names title the complement, triad and analogous rows.
	Names [3]string
}

// Harmony offers base's complement, triad and analogous colors.
func Harmony(label string, base s.Color, value *s.Color, o HarmonyOptions) ui.Element {
	c := ui.Current()
	if label == "" || value == nil {
		panic("color: Harmony needs a label and a color")
	}
	if o.Names == ([3]string{}) {
		o.Names = [3]string{"Complement", "Triad", "Analogous"}
	}
	t := ui.Untrack(c.Theme)
	l, ch, h := oklch(base)
	turn := func(by float64) s.Color { return s.Oklch(float32(l), float32(ch), float32(h+by)).SRGB() }
	groups := [3][]s.Color{{turn(180)}, {turn(120), turn(240)}, {turn(-30), turn(30)}}
	size := t.Space(9)
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Label(label)
	// 选中的颜色住进信号：视图只装配一轮，环若直接读 *value，点完会停在初次的颜色上。
	picked := ui.NewSignal(*value)
	return root.Children(func() {
		for g, cols := range groups {
			ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				kit.Muted(o.Names[g]).Style(s.Width(t.Space(24)))
				swatch(base, size, size)
				for i, col := range cols {
					b := kit.Press(ui.ButtonBase().Label(hexOf(col)).Tooltip(hexOf(col)).Style(s.Width(size), s.Height(size)).Style(s.Padding(t.Space(0.5)), s.Radius(t.Radius))).Key(i)
					ring := ui.AnimateColorTo(func() s.Color {
						if picked.Get() == col {
							return s.Palette.Accent
						}
						return s.Palette.Accent.Alpha(0)
					}, ui.Snappy)
					b.Style(s.BorderWidth(2), s.BorderColor(ring.Get)).Children(func() {
						swatch(col, size-t.Space(1)-4, size-t.Space(1)-4)
					})
					kit.Click(b, sound.Select, func() {
						picked.Set(col)
						*value = col
						root.SetChanged()
						kit.Log("Harmony", "picked", "row", g, "index", i)
					})
				}
			}).Key(g)
		}
	})
}

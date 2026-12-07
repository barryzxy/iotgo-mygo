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
	t := c.Theme()
	l, ch, h := oklch(base)
	turn := func(by float64) s.Color { return s.Oklch(float32(l), float32(ch), float32(h+by)).SRGB() }
	groups := [3][]s.Color{{turn(180)}, {turn(120), turn(240)}, {turn(-30), turn(30)}}
	size := t.Space(9)
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Label(label)
	return root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for g, cols := range groups {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(g)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .Width(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Names[g]).Style(s.Width(t.Space(24)))
				swatch(base, size, size)
				for i, col := range cols {
					c.Key(i)
					// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(hexOf(col)).Tooltip(hexOf(col)).Size(size, size).Style(s.Padding(t.Space(0.5)), s.Radius(t.Radius)))
					ring := s.Palette.Accent.Alpha(0)
					if col == *value {
						ring = s.Palette.Accent
					}
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					b.Border(2, b.AnimateColor("ring", ring, ui.Snappy)).Children(func() {
						swatch(col, size-t.Space(1)-4, size-t.Space(1)-4)
					})
					if kit.Clicked(b, sound.Select) {
						*value = col
						root.SetChanged()
						kit.Log("Harmony", "picked", "row", g, "index", i)
					}
				}
			})
		}
	})
}

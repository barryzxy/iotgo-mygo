package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Swatch is a named color.
type Swatch struct {
	Name  string
	Color style.Color
}

// ColorChoice is swatch radios; the chosen one rings.
func ColorChoice(label string, swatches []Swatch, selected *int) ui.Element {
	c := ui.Current()
	names := make([]string, len(swatches))
	for i, s := range swatches {
		names[i] = s.Name
	}
	distinct("ColorChoice", names)
	if label == "" || selected == nil || *selected < 0 || *selected >= len(swatches) {
		panic("choice: ColorChoice needs a label and a valid selection")
	}
	t := ui.Untrack(c.Theme)
	sel := ptrInt(selected)
	var group ui.Element
	group = ui.RadioGroup(func() {
		for i, sw := range swatches {
			idx, color := i, sw.Color
			b := ui.RadioBase(sel, idx).Label(sw.Name).Tooltip(sw.Name).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).
				Style(style.Padding(t.Space(0.75)), style.Radius(999)).Key(sw.Name)
			b.Style(style.BorderWidth(2), style.BorderColor(ui.AnimateColorTo(func() style.Color {
				if sel.Get() == idx {
					return style.Palette.Accent
				}
				return style.Palette.Accent.Alpha(0)
			}, quick).Get), style.Hover(style.BorderColor(style.Palette.Border)), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
			kit.Press(b).Children(func() {
				ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Radius(999), style.Background(color), style.BorderWidth(1), style.BorderColor(kit.Shade(0.1)))
			})
			kit.Change(b, sound.Select, func() {
				group.SetChanged()
				kit.Log("ColorChoice", "selected", "index", sel.Get())
			})
		}
	})
	return group.Label(label).Style(style.Direction(style.Horizontal), style.Wrap(true), style.Gap(t.Space(2)))
}

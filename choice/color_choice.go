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
	t := c.Theme()
	changed := false
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.RadioGroup(func() {
		for i, s := range swatches {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(s.Name)
			// TODO(mygo 1.0): .Padding(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.RadioBase(selected, i).Label(s.Name).Tooltip(s.Name).Size(t.Space(8), t.Space(8)).
				Style(style.Padding(t.Space(0.75)), style.Radius(999))
			ring := style.Palette.Accent.Alpha(0)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if *selected == i {
				ring = style.Palette.Accent
			} else if b.Hovered() {
				ring = style.Palette.Border
			}
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Border(2, b.AnimateColor("ring", ring, quick))
			kit.Press(b).Children(func() {
				// TODO(mygo 1.0): .Background(s.Color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Radius(999), style.Background(s.Color), style.BorderWidth(1), style.BorderColor(kit.Shade(0.1)))
			})
			changed = kit.Changed(b, sound.Select) || changed
		}
	}).Label(label).Style(style.Direction(style.Horizontal), style.Wrap(true), style.Gap(t.Space(2)))
	if changed {
		root.SetChanged()
		kit.Log("ColorChoice", "selected", "index", *selected)
	}
	return root
}

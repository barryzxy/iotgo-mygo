package choice

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SlotPicker is time slot chips; taken ones dim.
func SlotPicker(label string, slots, taken []string, selected *string) ui.Element {
	c := ui.Current()
	distinct("SlotPicker", slots)
	for _, s := range taken {
		if !slices.Contains(slots, s) {
			panic("choice: SlotPicker taken slot is unknown")
		}
	}
	if label == "" || selected == nil || *selected != "" && (!slices.Contains(slots, *selected) || slices.Contains(taken, *selected)) {
		panic("choice: SlotPicker needs a label and an empty or free selection")
	}
	t := c.Theme()
	changed := false
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.RadioGroup(func() {
		for _, s := range slots {
			busy := slices.Contains(taken, s)
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(s)
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.RadioBase(selected, s).Label(s).Disabled(busy).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius))
			bg, edge, fg := style.Palette.Background, style.Palette.Border, style.Palette.Text
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			switch {
			case *selected == s:
				bg, edge, fg = style.Palette.Accent, style.Palette.Accent, style.Palette.AccentText
			case !busy && b.Hovered():
				bg = style.Palette.SurfaceHover
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Background(b.AnimateColor("bg", bg, quick)).Border(1, b.AnimateColor("edge", edge, quick)).
				TextColor(b.AnimateColor("fg", fg, quick))
			kit.Press(b).Children(func() {
				text := ui.Text(s).Style(style.FontFeatures("tnum"))
				if busy {
					// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
					text.Strikethrough()
				}
			})
			changed = kit.Changed(b, sound.Select) || changed
		}
	}).Label(label).Style(style.Direction(style.Horizontal), style.Wrap(true), style.Gap(t.Space(2)))
	if changed {
		root.SetChanged()
		kit.Log("SlotPicker", "selected", "index", slices.Index(slots, *selected))
	}
	return root
}

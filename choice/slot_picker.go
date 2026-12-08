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
	t := ui.Untrack(c.Theme)
	sel := ptrString(selected)
	var group ui.Element
	group = ui.RadioGroup(func() {
		for _, slot := range slots {
			slot := slot
			busy := slices.Contains(taken, slot)
			b := ui.RadioBase(sel, slot).Label(slot).Disabled(busy).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius)).Key(slot)
			b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
				if sel.Get() == slot {
					return style.Palette.Accent
				}
				return style.Palette.Background
			}, quick).Get), style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color {
				if sel.Get() == slot {
					return style.Palette.Accent
				}
				return style.Palette.Border
			}, quick).Get), style.TextColor(ui.AnimateColorTo(func() style.Color {
				if sel.Get() == slot {
					return style.Palette.AccentText
				}
				return style.Palette.Text
			}, quick).Get), style.Hover(style.Background(style.Palette.SurfaceHover)), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
			kit.Press(b).Children(func() {
				text := ui.Text(slot).Style(style.FontFeatures("tnum"))
				if busy {
					text.Style(style.Strikethrough(true))
				}
			})
			kit.Change(b, sound.Select, func() {
				group.SetChanged()
				kit.Log("SlotPicker", "selected", "index", slices.Index(slots, sel.Get()))
			})
		}
	})
	return group.Label(label).Style(style.Direction(style.Horizontal), style.Wrap(true), style.Gap(t.Space(2)))
}

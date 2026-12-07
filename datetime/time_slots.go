package datetime

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimeSlots picks one of a day's slots; taken ones dim.
func TimeSlots(label string, slots, taken []time.Time, selected *time.Time) ui.Element {
	c := ui.Current()
	if label == "" || len(slots) == 0 || selected == nil {
		panic("datetime: TimeSlots needs a label, slots and a selection")
	}
	busy := make([]bool, len(slots))
	for i, s := range slots {
		if slices.ContainsFunc(slots[:i], s.Equal) {
			panic(fmt.Sprintf("datetime: TimeSlots slot %d repeats an earlier one", i))
		}
		busy[i] = slices.ContainsFunc(taken, s.Equal)
	}
	for i, s := range taken {
		if !slices.ContainsFunc(slots, s.Equal) {
			panic(fmt.Sprintf("datetime: TimeSlots taken %d is not a slot", i))
		}
	}
	pick := -1
	if !selected.IsZero() {
		if pick = slices.IndexFunc(slots, selected.Equal); pick < 0 || busy[pick] {
			panic("datetime: TimeSlots selection must be a free slot")
		}
	}
	t := c.Theme()
	loc := locale()
	shown, changed := pick, false
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.RadioGroup(func() {
		for i, s := range slots {
			name := i18n.FormatDate(loc, s, i18n.DateOptions{Skeleton: "jm"})
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): ui.RadioBase takes a signal in 1.0, not a pointer: keep pick in a *ui.Signal and pass it
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.RadioBase(&pick, i).Label(name).Disabled(busy[i]).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius))
			bg, edge, fg := style.Palette.Background, style.Palette.Border, style.Palette.Text
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			switch {
			case i == shown:
				bg, edge, fg = style.Palette.Accent, style.Palette.Accent, style.Palette.AccentText
			case !busy[i] && b.Hovered():
				bg = style.Palette.SurfaceHover
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Background(b.AnimateColor("bg", bg, ui.Snappy)).Border(1, b.AnimateColor("edge", edge, ui.Snappy)).
				TextColor(b.AnimateColor("fg", fg, ui.Snappy))
			kit.Press(b).Children(func() {
				text := kit.Numeric(name)
				if busy[i] {
					// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
					text.Strikethrough()
				}
			})
			changed = kit.Changed(b, sound.Select) || changed
		}
	}).Label(label).Style(style.Direction(style.Horizontal), style.Wrap(true), style.Gap(t.Space(2)))
	if changed {
		*selected = slots[pick]
		root.SetChanged()
		kit.Log("TimeSlots", "picked", "index", pick)
	}
	return root
}

package choice

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChipChoice is one choice among pill chips.
func ChipChoice(label string, options []string, selected *string) ui.Element {
	c := ui.Current()
	distinct(who("ChipChoice", label), options)
	if label == "" || selected == nil || !slices.Contains(options, *selected) {
		panic("choice: " + who("ChipChoice", label) + " needs a label and a valid selection")
	}
	t := c.Theme()
	changed := false
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.RadioGroup(func() {
		for _, option := range options {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(option)
			// TODO(mygo 1.0): .Padding(theme.InsetChip.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			chip := ui.RadioBase(selected, option).Label(option).Style(s.Padding(theme.InsetChip.Pad()), s.Radius(999))
			bg, fg := s.Palette.Surface, s.Palette.Text
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if option == *selected {
				bg, fg = s.Palette.Accent.Alpha(0.14), s.Palette.Accent
			} else if chip.Hovered() {
				bg = s.Palette.SurfaceHover
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			chip.Background(chip.AnimateColor("bg", bg, quick)).TextColor(chip.AnimateColor("fg", fg, quick))
			kit.Press(chip).Children(func() { ui.Text(option).Style(s.SingleLine(true)) })
			changed = kit.Changed(chip, sound.Select) || changed
		}
	}).Label(label).Style(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(t.Space(2)))
	if changed {
		root.SetChanged()
		kit.Log("ChipChoice", "selected", "index", slices.Index(options, *selected))
	}
	return root
}

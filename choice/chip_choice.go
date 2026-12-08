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
	t := ui.Untrack(c.Theme)
	sel := ptrString(selected)
	return ui.RadioGroup(func() {
		for _, option := range options {
			opt := option
			chip := ui.RadioBase(sel, opt).Label(opt).Style(s.Padding(theme.InsetChip.Pad()), s.Radius(999)).Key(opt)
			chip.Style(s.Dynamic(func() s.Attr {
				if sel.Get() == opt {
					return s.Of(s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent))
				}
				return s.Of(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)))
			}), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
			kit.Press(chip).Children(func() { ui.Text(opt).Style(s.SingleLine(true)) })
			chip.OnChange(func() {
				sound.Play(sound.Select)
				kit.Log("ChipChoice", "selected", "index", slices.Index(options, sel.Get()))
			})
		}
	}).Label(label).Style(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(t.Space(2)))
}

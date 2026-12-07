package choice

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Plan is a priced plan card's copy.
type Plan struct {
	Name, Price, Period, Note string
}

// PlanChoice is plan radio cards with prices.
func PlanChoice(label string, plans []Plan, selected *string) ui.Element {
	c := ui.Current()
	names := make([]string, len(plans))
	for i, p := range plans {
		if p.Price == "" {
			panic("choice: PlanChoice plans need a price")
		}
		names[i] = p.Name
	}
	distinct("PlanChoice", names)
	if label == "" || selected == nil || !slices.Contains(names, *selected) {
		panic("choice: PlanChoice needs a label and a valid selection")
	}
	t := c.Theme()
	changed := false
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.RadioGroup(func() {
		for _, p := range plans {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(p.Name)
			// TODO(mygo 1.0): .MinWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.RadioBase(selected, p.Name).Label(p.Name).Style(s.Direction(s.Vertical), s.Grow(1), s.Basis(0), s.MinWidth(t.Space(40)), s.Align(s.Stretch), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius+2))
			on := *selected == p.Name
			edge, fill := s.Palette.Border, s.Palette.Background
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if on {
				edge, fill = s.Palette.Accent, s.Palette.Accent.Alpha(0.05)
			} else if b.Hovered() {
				edge = t.Border.Mix(t.Text, 0.25)
			}
			// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Background(b.AnimateColor("fill", fill, ui.Snappy)).Border(1, b.AnimateColor("edge", edge, ui.Snappy)).
				Shadow(0, 1, 3, 0, kit.Shade(0.06))
			kit.Lift(b).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
					dot(b, on)
					ui.Text(p.Name).Style(s.FontWeight(s.Bold))
				})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(1.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(p.Price).Style(s.FontSize(t.Rem(1.8)), s.FontWeight(s.Bold))
					if p.Period != "" {
						// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(p.Period).Style(s.Padding(0, 0, t.Space(1), 0))
					}
				})
				if p.Note != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(p.Note).Style(s.FontSize(t.Rem(0.85)))
				}
			})
			changed = kit.Changed(b, sound.Select) || changed
		}
	}).Label(label).Style(s.Direction(s.Horizontal), s.Wrap(true), s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch))
	if changed {
		root.SetChanged()
		kit.Log("PlanChoice", "selected", "index", slices.Index(names, *selected))
	}
	return root
}

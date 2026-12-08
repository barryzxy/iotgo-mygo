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
	t := ui.Untrack(c.Theme)
	sel := ptrString(selected)
	var group ui.Element
	group = ui.RadioGroup(func() {
		for _, p := range plans {
			plan := p
			b := ui.RadioBase(sel, plan.Name).Label(plan.Name).Style(s.Direction(s.Vertical), s.Grow(1), s.Basis(0), s.MinWidth(t.Space(40)), s.Align(s.Stretch), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius+2)).Key(plan.Name)
			bHot := wireHover(b)
			on := func() bool { return sel.Get() == plan.Name }
			// 颜色要跟着选中和悬停变：动画建一次，compute 里读信号，别在 Dynamic 现造。
			fill := ui.AnimateColorTo(func() s.Color {
				if on() {
					return s.Palette.Accent.Alpha(0.05)
				}
				return s.Palette.Background
			}, ui.Snappy)
			edge := ui.AnimateColorTo(func() s.Color {
				switch {
				case on():
					return s.Palette.Accent
				case bHot.Get():
					return t.Border.Mix(t.Text, 0.25)
				}
				return s.Palette.Border
			}, ui.Snappy)
			b.Style(s.Background(fill.Get), s.BorderWidth(1), s.BorderColor(edge.Get), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)}), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
			kit.Lift(b).Children(func() {
				ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
					dot(on)
					ui.Text(plan.Name).Style(s.FontWeight(s.Bold))
				})
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
					ui.Text(plan.Price).Style(s.FontSize(t.Rem(1.8)), s.FontWeight(s.Bold))
					if plan.Period != "" {
						kit.Muted(plan.Period).Style(s.Padding(0, 0, t.Space(1), 0))
					}
				})
				if plan.Note != "" {
					kit.Muted(plan.Note).Style(s.FontSize(t.Rem(0.85)))
				}
			})
			kit.Change(b, sound.Select, func() {
				group.SetChanged()
				kit.Log("PlanChoice", "selected", "index", slices.Index(names, sel.Get()))
			})
		}
	}).Label(label).Style(s.Direction(s.Horizontal), s.Wrap(true), s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch))
	return group
}

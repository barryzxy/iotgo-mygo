package marketing

import (
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PricingTableOptions word the table; Yearly shows yearly prices.
type PricingTableOptions struct {
	PlanWords
	Yearly bool
}

// PricingTable sets plans side by side; cue Tap.
func PricingTable(plans []Plan, picked *string, o PricingTableOptions) ui.Element {
	c := ui.Current()
	names := make([]string, len(plans))
	for i, p := range plans {
		validPlan("PricingTable", p)
		names[i] = p.Name
	}
	unique("PricingTable", names)
	if len(plans) == 0 || picked == nil || *picked != "" && !slices.Contains(names, *picked) {
		panic("marketing: PricingTable needs plans and a picked name among them")
	}
	o.fill()
	t := c.Theme()
	// The picked plan is a signal: the cards read it, so choosing one turns
	// its button into Current and disables it without a rebuild.
	sel := ptrString(picked)
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Stretch)).Role(ui.RoleGroup)
	root.Children(func() {
		for i, p := range plans {
			ui.Column().Style(s.Grow(1), s.Basis(t.Space(40)), s.MinWidth(0)).Children(func() {
				_, choose := planCard(p, o.Yearly, func() bool { return sel.Get() == p.Name }, o.PlanWords)
				choose.OnClick(func() {
					if p.Name != sel.Peek() {
						sel.Set(p.Name)
						sound.Play(sound.Tap)
						kit.Log("PricingTable", "picked", "index", i)
					}
				})
			}).Key(strconv.Quote(p.Name))
		}
	})
	return root
}

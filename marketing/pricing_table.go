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
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Stretch)).Role(ui.RoleGroup)
	root.Children(func() {
		for i, p := range plans {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(strconv.Quote(p.Name))
			// TODO(mygo 1.0): .Basis(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.Basis(t.Space(40)), s.MinWidth(0)).Children(func() {
				_, choose := planCard(p, o.Yearly, p.Name == *picked, o.PlanWords)
				if choose.Clicked() && p.Name != *picked {
					*picked = p.Name
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("PricingTable", "picked", "index", i)
				}
			})
		}
	})
	return root
}

package navigation

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// PillTabsOptions tune PillTabs.
type PillTabsOptions struct {
	Placement TabPlacement
	Justify   TabJustify
	NoSlide   bool
	Prefix    func(c *ui.Context)
	Suffix    func(c *ui.Context)
	Leading   func(c *ui.Context, i int, size float32)
	Trailing  func(c *ui.Context, i int, size float32)
}

// PillTabs are tabs whose pill slides to the chosen one.
func PillTabs(c *ui.Context, label string, names []string, active *int, o PillTabsOptions) ui.Element {
	tabs("PillTabs", label, names, active)
	var picked bool
	root, panel := TabBar(c, active, tabItems(names), TabBarOptions{
		Look: TabLookSegment, Overflow: TabOverflowNone, NoSlide: o.NoSlide, Prefix: o.Prefix,
		Suffix: o.Suffix, Leading: o.Leading, Trailing: o.Trailing,
		Placement: o.Placement, Justify: o.Justify, Changed: func(int) { picked = true },
	})
	panel.Label(label)
	if picked {
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("PillTabs", "picked", "index", *active)
	}
	return root
}

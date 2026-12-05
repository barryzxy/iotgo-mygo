package navigation

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// VerticalTabsOptions tune VerticalTabs.
type VerticalTabsOptions struct {
	Placement TabPlacement
	Justify   TabJustify
	NoSlide   bool
	Prefix    func(c *ui.Context)
	Suffix    func(c *ui.Context)
	Leading   func(c *ui.Context, i int, size float32)
	Trailing  func(c *ui.Context, i int, size float32)
}

// VerticalTabs are tabs in a column; the indicator slides.
func VerticalTabs(c *ui.Context, label string, names []string, active *int, o VerticalTabsOptions) ui.Element {
	tabs("VerticalTabs", label, names, active)
	placement := o.Placement
	if placement == TabPlacementAuto {
		placement = TabPlacementLeft
	}
	var picked bool
	root, panel := TabBar(c, active, tabItems(names), TabBarOptions{
		Look: TabLookHighlight, Placement: placement, Justify: o.Justify, Overflow: TabOverflowNone,
		NoSlide: o.NoSlide, Prefix: o.Prefix, Suffix: o.Suffix, Leading: o.Leading,
		Trailing: o.Trailing, Changed: func(int) { picked = true },
	})
	panel.Label(label)
	if picked {
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("VerticalTabs", "picked", "index", *active)
	}
	return root
}

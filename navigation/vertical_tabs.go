package navigation

import (
	"github.com/barryzxy/iotgo-mygo/kit"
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
func VerticalTabs(label string, names []string, active *int, o VerticalTabsOptions) ui.Element {
	tabs("VerticalTabs", label, names, active)
	placement := o.Placement
	if placement == TabPlacementAuto {
		placement = TabPlacementLeft
	}
	// Changed 在点击那一刻同步触发，日志直接写在回调里。
	root, _ := TabBar(active, tabItems(names), TabBarOptions{
		Label: label, Look: TabLookHighlight, Placement: placement, Justify: o.Justify,
		Overflow: TabOverflowNone, NoSlide: o.NoSlide, Prefix: o.Prefix, Suffix: o.Suffix,
		Leading: o.Leading, Trailing: o.Trailing,
		Changed: func(i int) { kit.Log("VerticalTabs", "picked", "index", i) },
	})
	return root
}

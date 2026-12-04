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
	res := drawTabs(c, active, tabItems(names), tabsConfig{
		look:     lookHighlight,
		axis:     barAxis(o.Placement, axisLeft),
		just:     barJustify(o.Justify, justifyStart),
		flow:     flowNone,
		noSlide:  o.NoSlide,
		prefix:   o.Prefix,
		suffix:   o.Suffix,
		leading:  o.Leading,
		trailing: o.Trailing,
	})
	res.list.Label(label)
	if res.changed {
		res.root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("VerticalTabs", "picked", "index", *active)
	}
	return res.root
}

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
	res := drawTabs(c, active, tabItems(names), tabsConfig{
		look:     lookSegment,
		axis:     barAxis(o.Placement, axisTop),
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
		kit.Log("PillTabs", "picked", "index", *active)
	}
	return res.root
}

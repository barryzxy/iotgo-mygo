package navigation

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// UnderlineTabsOptions tune UnderlineTabs.
type UnderlineTabsOptions struct {
	Placement TabPlacement
	Justify   TabJustify
	NoSlide   bool
	Prefix    func(c *ui.Context)
	Suffix    func(c *ui.Context)
	Leading   func(c *ui.Context, i int, size float32)
	Trailing  func(c *ui.Context, i int, size float32)
}

// UnderlineTabs are tabs whose underline slides to the chosen one.
func UnderlineTabs(c *ui.Context, label string, names []string, active *int, o UnderlineTabsOptions) ui.Element {
	tabs("UnderlineTabs", label, names, active)
	res := drawTabs(c, active, tabItems(names), tabsConfig{
		look:     lookLine,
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
		kit.Log("UnderlineTabs", "picked", "index", *active)
	}
	return res.root
}

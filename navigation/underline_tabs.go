package navigation

import (
	"github.com/barryzxy/iotgo-mygo/kit"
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
	var picked bool
	// 命名、切换与音效都在引擎里了，门面只剩变更记录一句。
	root, _ := TabBar(c, active, tabItems(names), TabBarOptions{
		Label: label, Overflow: TabOverflowNone, NoSlide: o.NoSlide, Prefix: o.Prefix,
		Suffix: o.Suffix, Leading: o.Leading, Trailing: o.Trailing,
		Placement: o.Placement, Justify: o.Justify, Changed: func(int) { picked = true },
	})
	if picked {
		kit.Log("UnderlineTabs", "picked", "index", *active)
	}
	return root
}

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
func UnderlineTabs(label string, names []string, active *int, o UnderlineTabsOptions) ui.Element {
	tabs("UnderlineTabs", label, names, active)
	// 命名、切换与音效都在引擎里了，门面只剩变更记录一句；回调在点击那一刻同步
	// 触发，所以日志直接写在 Changed 里，而不是等这一轮画完再读标志。
	root, _ := TabBar(active, tabItems(names), TabBarOptions{
		Label: label, Overflow: TabOverflowNone, NoSlide: o.NoSlide, Prefix: o.Prefix,
		Suffix: o.Suffix, Leading: o.Leading, Trailing: o.Trailing,
		Placement: o.Placement, Justify: o.Justify,
		Changed: func(i int) { kit.Log("UnderlineTabs", "picked", "index", i) },
	})
	return root
}

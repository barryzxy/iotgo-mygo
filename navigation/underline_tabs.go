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
	var picked bool
	// TabBar 只把切换汇报给回调，音效与变更记录等收尾在这里补。
	root, panel := TabBar(c, active, tabItems(names), TabBarOptions{
		Overflow: TabOverflowNone, NoSlide: o.NoSlide, Prefix: o.Prefix, Suffix: o.Suffix,
		Leading: o.Leading, Trailing: o.Trailing, Placement: o.Placement, Justify: o.Justify,
		Changed: func(int) { picked = true },
	})
	panel.Label(label)
	if picked {
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("UnderlineTabs", "picked", "index", *active)
	}
	return root
}

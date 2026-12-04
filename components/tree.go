package components

// tree.go 是节点树的壳。
//
// 底座选 ui.Outline 而不是 ui.Tree，这三件事决定了它：树是按 ID 组织的
// （设备→通道→寄存器，串口→从站→点表），OutlineState.Open 用 ui.Selection[K]
// 记哪些节点展开，一个键加一个 children 回调就够；而 ui.TreeItem 要的是每
// 节点一个 *bool，动态节点树为此得先养一份稳定的指针表。上千行时 Outline 只
// 建看得见的行，ui.Tree 建全部。
//
// 缩进、箭头、键盘（Right 展开、Left 收起）、选中都在原生里，颜色读
// c.Theme()，所以这里只补空态与一行怎么摆。

import (
	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// TreeProps 配置树外壳，零值即可用。
type TreeProps struct {
	// Empty 是一个节点都没有时画在树位置上的空态；标题留空就什么都不画。
	Empty EmptyProps
	// Loading 表示子项还在路上，画转圈而不是「暂无数据」。
	Loading bool
	// Indent 是每层缩进的 DIP；0 用原生的 theme Space(4)。
	Indent float32
}

// Tree 画一棵树：roots 在最上层，展开的节点下面是 children 给的子项，
// row 建一行的内容（通常就是 TreeRow）。
//
// children 的结果变了要记得把 s.Generation 推一格，否则 Outline 会接着用它
// 记住的那份行，新加的节点不出现；没设 Generation 时它每帧重走一遍展开的
// 节点，小树无所谓，大树就会卡。
func Tree[K comparable](c *ui.Context, s *ui.OutlineState[K], roots []K, children func(K) []K, row func(item K), p TreeProps) ui.Element {
	if p.Indent > 0 && s.Indent == 0 {
		s.Indent = p.Indent
	}
	if len(roots) == 0 && (p.Loading || p.Empty.Title != "") {
		box := ui.Column(c).Grow(1).MinHeight(0)
		box.Children(func() { drawListPlaceholder(c, p.Empty, p.Loading) })
		return box
	}
	return ui.Outline(c, s, roots, children, row).Grow(1).MinHeight(0)
}

// TreeRowProps 是一行节点的样子。图标与右侧文字都可以不给。
type TreeRowProps struct {
	// Icon 是节点类型的提示（目录、设备、寄存器、通道）。名字就在旁边，
	// 所以图标只是辅助，不代替文字。
	Icon *ui.SVG
	// Trailing 是右侧的次要文字：数量、地址、状态。
	Trailing string
	// Muted 把名字也画成次要墨色，用于禁用、离线这类不该抢眼的节点。
	Muted bool
	// Bold 把名字加粗，用于分组头这类层级更高的行。
	Bold bool
}

// TreeRow 在 Tree 的 row 里画「图标 + 名字 + 右侧次要文字」一行。
//
// 它占满行宽（Grow(1)）好让整行都能点、名字长了省略而不是把右侧文字顶出去，
// 这两件事每棵树都要重写一遍，所以放在这里。
func TreeRow(c *ui.Context, label string, p TreeRowProps) ui.Element {
	t := c.Theme()
	name := t.TextMuted
	if !p.Muted {
		name = t.Text
	}
	row := ui.Row(c).Grow(1).MinWidth(0).Gap(theme.Space(c, 1.5)).AlignItems(ui.Center)
	row.Children(func() {
		if p.Icon != nil {
			u := theme.Icon(c, theme.SizeSM)
			ui.Icon(c, p.Icon).Size(u, u).Shrink(0).TextColor(t.TextMuted)
		}
		txt := ui.Text(c, label).Grow(0).Shrink(1).SingleLine().TextColor(name)
		if p.Bold {
			txt.Bold()
		}
		if p.Trailing != "" {
			ui.Text(c, p.Trailing).FontSize(theme.FontSize(c, .9)).TextColor(t.TextMuted).Shrink(0)
		}
	})
	return row
}

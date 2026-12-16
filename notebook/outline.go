package notebook

import (
	"sort"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// noteOutlineCurrent 说这一帧该把大纲上的哪一行当作当前（下标，-1 为没有）。
//
// 编辑与双栏那一态认光标：树里的行号按文档顺序递增（CollapseOutline 只删行不重排），
// 所以二分找「最后一个不越过光标的」就够了，几百行的正文里每帧整列扫一遍换不来更多信息。
// 点在标题上，光标就落在那一行，于是亮的是点中的那一级，不是它的父级。
//
// 纯阅读那一态没有光标可读（markdown.View 滚到锚点之后不回读位置），只能认人最后点中的
// 那一条：不记这一笔，点哪一条都不亮，那一列看着就像坏了。
func noteOutlineCurrent(items []notes.OutlineBranch, mode, cursorLine int, chosen string) int {
	if mode == noteModePreview {
		for i, one := range items {
			if one.Path == chosen {
				return i
			}
		}
		return -1
	}
	return sort.Search(len(items), func(i int) bool {
		return items[i].Item.Line > cursorLine
	}) - 1
}

// noteOutlineIsAncestor 说 path 那一节是不是挂在 chain（当前那一节的完整 Path）底下的祖辈。
// 只判前缀相等不够：Path 是「/slug#同级序号」一段段落起来的，/甲#1 恰好是 /甲#10 的前缀，
// 可它是这位的哥哥而不是父亲——必须连下一段的那个分隔符一起吃进来才算压在下面。
func noteOutlineIsAncestor(path, chain string) bool {
	return chain != "" && path != chain && strings.HasPrefix(chain, path+"/")
}

// outline 是正文右边那一列标题。它挂在自己那一格 key（noteTextSeen，见 render.go）上重装，不跟着
// 正文那一块等 rev：1.0 的视图只装配一轮，而人打字只动编辑器的 buffer——把这一列留在 rev 那一块里，
// 刚写下的「# 一级 / ## 二级」就要切一次三态（切三态才推 rev）才出现在列上。挂上版本之后重装只
// 发生在这 180 DIP 宽的一列里，正文那一半（编辑器自己的脸、焦点、滚动）一步也不动。
func (nw *Window) outline(d *noteDraft) {
	if nw.outlineFor != nw.view.Selected {
		// 换了一篇先清账：上一版的 Path 压在这一篇的某一行上，那几节就会看起来凭空少了。
		// 这一笔放在「这一篇能不能画大纲」之前：绕去一篇没有草稿的笔记再回来，早退那一趟
		// 没清成的话，这一篇就平白有一条亮着、还有几节收着。
		nw.outlineFor = nw.view.Selected
		nw.outlineCollapsed = nil
		nw.outlineChosen = ""
	}
	if !nw.view.outline() || d == nil || d.state == nil || d.state.Buffer == nil {
		return
	}
	// kit.Hold 那一层照旧要：弹层开着时（斜杠菜单也在内）不拆这一列，等层收了 key 自己补一跳。
	// 光标行从 key 里接过来用，不在重装的这一趟里再读一次 State：那是个要跟踪的读数。
	ui.DynamicOn(kit.Hold(func() noteTextSeen { return noteTextNow(d.state) }), func(seen noteTextSeen) {
		nw.outlineColumn(d, seen.line)
	})
}

// outlineColumn 是那一列的脸，形状是一棵树：每一节按它的级别缩进，底下压着更深一节的带一枚
// 三角，点三角收拢那一节的子树，点标题跳过去。宽度定死（与树同一理由：它是这一篇的索引，
// 不是另一篇正文），整列可滚——几十个标题的长文不然就把正文顶出窗口。抽出来只为了上面那一格
// key 能把重装圈在这一列里。
func (nw *Window) outlineColumn(d *noteDraft, cursorLine int) {
	a := nw.a
	p := nw.ink()
	all := notes.OutlineTree(notes.Outline(d.state.Buffer.String()))
	items := notes.CollapseOutline(all, nw.outlineCollapsed)
	ui.Column().Key("note-outline").Style(style.Overflow(style.Clip), style.Radius(4), style.BorderColor(p.hairline), style.BorderWidth(1), style.MinHeight(0), style.Height(style.Fill), style.NoShrink(true), style.Width(noteOutlineWidth)).Children(func() {
		typography.Text(a.tr("Outline"), typography.TextOptions{Color: p.muted,
			Size: 10.5}).Style(style.Padding(6, 8), style.Shrink(0))
		if len(all) == 0 {
			// 开关按下什么也没多出来，人会以为那颗是坏的：一句说明比一条空栏有用。
			typography.Text(a.tr("Headings you write will be listed here."), typography.TextOptions{Color: p.faint,
				Size: 11}).Style(style.Padding(0, 8), style.Shrink(0))
			return
		}
		// 高亮哪一条由 noteOutlineCurrent 说：编辑那一态跟光标走（重装这一列的正是那一行），
		// 纯阅读那一态没有光标可读，只能认最后点中的那一条。
		cur := noteOutlineCurrent(items, nw.view.Mode, cursorLine, nw.outlineChosen)
		// 当前那一节的整条 Path：祖先那几行要比同列其他行亮一点点，好让「我现在在哪一节」
		// 连同它属于谁一起看出来。链本身仍只有一行加粗带底色，不跟着一起亮。
		var chain string
		if cur >= 0 {
			chain = items[cur].Path
		}
		// ScrollArea 的内容只能走第三个参数（闭包），链式 .Children 只会填进它返回的外层 Box。
		// State 由 app 按 key 存：这一列每打一个字就重装一次，位置留在格子自己身上就会
		// 被每次重建忘掉，大纲滚到下半截的人半秒后又回到开头。
		layout.ScrollArea(layout.ScrollAreaOptions{State: nw.a.innerScrollState("note-outline")}, func() {
			ui.Column().Key("note-outline-rows").Style(style.Padding(2, 4), style.Gap(1)).Children(func() {
				for i, one := range items {
					nw.outlineRow(one, i == cur, noteOutlineIsAncestor(one.Path, chain))
				}
			})
		}).Key("note-outline-scroll").Style(style.Grow(1), style.MinHeight(0))
	})
}

// outlineRow 是大纲树上的一行：一枚三角（只有带子节的才有）加一颗把这一行剩下的宽度全吃
// 下来的跳转按钮。两件事分给两颗元素，是因为想收拢子树的人并不想把光标也送到那一节去。
//
// ancestor 说这一行是当前那一行的祖辈，只换文字亮度不改其他画法：层级归属是一条弱线索，
// 抢不过「我在哪一节」那条强线索（加粗 + 底色），所以它绝不能也一起 Checked 或加底色。
//
// 跳转那颗必须自己铺满，文字也必须画在它里面。上一版的文字画在了按钮外面（成了它的兄弟
// 节点），于是命中区只剩上下那六 DIP 的内边距：点在标题文字上什么也不发生，看上去就像
// 大纲根本不许点。
func (nw *Window) outlineRow(one notes.OutlineBranch, current, ancestor bool) {
	a := nw.a
	p := nw.ink()
	ui.Row().Key("note-outline-row-"+one.Path).Style(style.Padding(0, float32(one.Depth)*10), style.NoShrink(true), style.Align(style.Center), style.Gap(2)).Children(func() {
		if one.Branch {
			open := !nw.outlineCollapsed[one.Path]
			name, tip := "chevron-right", a.tr("Expand this section")
			if open {
				name, tip = "chevron-down", a.tr("Collapse this section")
			}
			fold := foldBtn(name, tip)
			// 收没收要说给读屏的（Expanded）：只换一个箭头图标，看不见的人无从知道
			// 这一节底下还有没有东西。
			fold.Expanded(open)
			fold.OnClick(func() {
				nw.foldOutline(one.Path)
			})
		} else {
			// 没有子节的占住三角那一格，上下两行的标题才在同一条竖线上（左边那棵树同一条讲究）。
			ui.Box().Style(style.NoShrink(true), style.Width(18))
		}
		// 三档亮度：同列其他行取 muted，祖先链往 text 走一半，当前行 text 再加粗与底色。
		// 中间这一档不在库里另添一支 token：它只是 muted 与 text 之间的一步，从本帧这两色
		// 混出来，跟着主题与强调色走，也与 modbus 那支仓的写法取同一个数。
		color := p.muted
		switch {
		case current:
			color = p.text
		case ancestor:
			color = p.muted.Mix(p.text, 0.5)
		}
		// 用 ui.ButtonBase 而不是 ui.Row 加 .Clicked()：ButtonBase 是内核承诺「收点击、也收
		// Enter 与空格」的那一种元素（与 railItem 同一个写法），顺手让这一列能用键盘走下去。
		row := ui.ButtonBase().Key("note-outline-jump-"+one.Path).Style(style.Background(style.Transparent), style.NoShrink(true), style.MinWidth(0), style.Grow(1), style.Justify(style.Start), style.Radius(4), style.Padding(3, 6), style.Align(style.Center), style.Gap(4)).Label(one.Item.Text)
		if current {
			row.Style(style.Background(p.hover))
		}
		// 「这一条是当前」也得说给读屏的（与库那棵树同一口径：选中的那条按 Checked 报），
		// 不然这一层只有颜色与字重两条看不见的线索。
		row.Checked(current)
		row.Children(func() {
			txt := typography.Text(one.Item.Text, typography.TextOptions{Color: color,
				Size: 11.5}).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis(dash))
			if current {
				txt.Style(style.FontWeight(style.Bold))
			}
		})
		// 这一颗改的是视图后面要读的两笔（outlineChosen 与光标），1.0 的视图不重装配：
		// 自己推一格，否则点了哪一条都不亮，看着就像这列坏了。
		row.OnClick(func() {
			// 先记下点中的是哪一条：纯阅读那一态没有光标可跟，高亮只认这一笔。
			nw.outlineChosen = one.Path
			nw.noteJumpTo(one.Item)
			nw.a.redraw()
		})
	})
}

// foldOutline 收拢或展开大纲树上的那一节。它只改这一列的画法，不动正文，也不进 settings：
// 收到哪一节是这一次看稿的手势，不是一档持久偏好（与 NoOutline 那颗开关两回事）。
func (nw *Window) foldOutline(path string) {
	if nw.outlineCollapsed == nil {
		nw.outlineCollapsed = map[string]bool{}
	}
	if nw.outlineCollapsed[path] {
		delete(nw.outlineCollapsed, path)
	} else {
		nw.outlineCollapsed[path] = true
	}
	nw.a.redraw()
}

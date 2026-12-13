package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VirtualListOptions 用于配置 VirtualList。
type VirtualListOptions struct {
	// Height 为列表高度；零则用默认。
	Height float32
	// RowPadding 覆盖行内边距（默认 theme.InsetRow）。
	// 密树与文件列表可用 InsetBar 或 InsetChip 压行距。
	RowPadding theme.Inset
	// KeepAccent 让选中行保持 accent，无论键盘在谁。
	// 无则随 AppKit：accent 标箭头所在列表，失焦选中行退回 pressed 色，
	// 且不再响应指针。旁侧控件占键盘时须开，如编辑器旁文件树、
	// 搜索框下结果；行义与外观保持一致。
	KeepAccent bool
	// DragRows 让行可拖出列表，类似 Element.Drag 携值；
	// 挂在列表行上，行仍可点选与按键（行内拖源会抢 press 并
	// 阻止选中）。不可拖返回 nil。
	DragRows func(rows []int) any
	// Picked 报告用户选中行，为本帧下标；
	// 宿主应存 key/id 等含义，而非过滤后的位置。
	Picked func(row int)
	// Submitted 报告回车或双击选中行，为本帧下标；
	// 与 Table、GridTable 同名同义：选中只是把光标放好，
	// 提交才是「就它了」。双击不计第二次 Picked，
	// 内核把两击合成一次激活。含义归宿主：选择器就此载入，
	// 文件树打开文件。
	Submitted func(row int)
	// Keys 让宿主在列表之前接键盘，返回 true 即这键归宿主、
	// 不再落到列表动光标。列表只认上下（它不知道层级），
	// Tree 便用它接住左右的折叠；其余键照旧。
	Keys func(k ui.KeyEvent) bool
}

// VirtualList 只构建视口内行。chosen 可 nil，signal 持选中行，
// -1 为无；属列表自身，移动光标不必重建行，用户选中会写回。
// row 绘制行，并拿到列表行元素以挂上下文菜单：
// 菜单键向列表选中行索取，内核问行而非行内子件。
func VirtualList(label string, n int, chosen *ui.Signal[int], row func(i int, r ui.ListRow), o VirtualListOptions) ui.Element {
	c := ui.Current()
	at := -1
	if chosen != nil {
		at = chosen.Peek()
	}
	if label == "" || n < 0 || row == nil || (chosen != nil && (at < -1 || at >= n)) {
		panic(fmt.Sprintf("data: VirtualList %q needs a row count, rows and a choice in range", label))
	}
	t := ui.Untrack(c.Theme)
	// Key 住这一列：宿主换篇推 rev 时外层可能重装，没有名字的列表会被拆掉，滚动回到顶上。
	root := ui.Column().Key(label).Style(s.Width(s.Fill), s.Height(height(o.Height)))
	root.Children(func() {
		l := ui.List(index(n), func(i int) int { return i }, func(i int, listRow ui.ListRow) {
			pad := o.RowPadding
			if pad == 0 {
				pad = theme.InsetRow
			}
			r := ui.Row().Style(s.Width(s.Fill), s.Padding(pad.Pad()))
			kit.Arrive(r, s.Transform{Y: t.Space(2)}, 0).Children(func() { row(i, listRow) })
		}).Label(label).Style(s.Grow(1))
		// 选中态归列表，不由外包层绘制；宿主自绘会双外观，
		// 焦点决定显示哪一种。
		if chosen != nil {
			l.Select(chosen)
		}
		if o.KeepAccent {
			l.KeepAccent()
		}
		// 行数变了仍钉住视口位置，别跟着顶行那一项跑。
		l.KeepOffset(true)
		if o.DragRows != nil {
			l.DragRows(o.DragRows)
		}
		// 激活（回车、双击）与选中分开接线：内核已把两击
		// 合成一次激活，故此处不再补 Picked。
		if o.Submitted != nil {
			l.OnActivate(o.Submitted)
		}
		if o.Keys != nil {
			// OnKey 跑在列表自己动光标之前，返回 true 便把这键留下：
			// 树用它把左右按在目录行上翻成折叠，上下仍归列表。
			l.OnKey(o.Keys)
		}
		l.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Select)
			// chosen 可 nil，有 signal 才读下标；
			// 其镜像指针在 handler 后一 tick 才落地。
			if chosen != nil {
				at := chosen.Peek()
				kit.Log("VirtualList", "chose", "index", at)
				if o.Picked != nil {
					o.Picked(at)
				}
			} else {
				kit.Log("VirtualList", "moved")
			}
		})
		// Key 必须在链式配置之后挂：Key 返回的是 Element，不再带 List 的方法。
		l.Key("rows")
	})
	return root
}

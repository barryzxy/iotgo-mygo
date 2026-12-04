package components

// list.go 是 ui.List 的薄外壳，与 table.go 同一个取舍：虚拟行、键盘导航、
// 选中与拖拽重排、按 ui.Theme 上色都在原生里做完了，这里只补「没有行时
// 说什么」和把行号换成条目本身。
//
// 行的键（ListState.Key）不在这里代劳：它决定焦点与选中跟着哪条数据走，
// 宿主在自己的 ListState 上设一次就好，外壳再给一套写法只会让两处互相覆盖。

import (
	"github.com/egoist/mygo/ui"
)

// ListProps 配置列表外壳，零值即可用（空着不画提示、不在加载）。
type ListProps struct {
	// Empty 是没有行时画在原来列表位置的空态；标题留空就什么都不画。
	Empty EmptyProps
	// Loading 表示行还在路上，画转圈而不是「暂无数据」。
	Loading bool
}

// List 画一张 rows 的虚拟列表，row 收到行号和这一行的条目本身。
//
// 与 Table 不同，列表没有表头要留住，所以没有行时整片换成提示；行回来时
// 原生会接着用 s 里记着的滚动位置，不必在这里做过渡。
func List[T any](c *ui.Context, s *ui.ListState, rows []T, row func(index int, item T), p ListProps) ui.Element {
	if len(rows) == 0 && (p.Loading || p.Empty.Title != "") {
		box := ui.Column(c).Grow(1).MinHeight(0)
		box.Children(func() { drawListPlaceholder(c, p.Empty, p.Loading) })
		return box
	}
	return ui.List(c, s, len(rows), func(index int) {
		row(index, rows[index])
	}).Grow(1).MinHeight(0)
}

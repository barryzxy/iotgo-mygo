package flow

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NodeSearchOptions 调节搜索面板。
type NodeSearchOptions struct {
	// Graph 提供查询所筛选的节点。
	Graph *FlowGraph
	// Show 控制面板；× 按钮与选中项会清空。
	Show *ui.Signal[bool]
	// Limit 限制结果行数；0 表示八行。
	Limit int
	// Change 在选中节点后运行。
	Change func()
}

// NodeSearch 是 Ctrl+K 面板，查找节点并居中。
//
// 宿主拥有快捷键：自行按键处理中切换 Show，
// 因此处的浮层不得在 pass 中注册快捷键。
func NodeSearch(st *EditorState, o NodeSearchOptions) (root ui.Element) {
	if o.Show == nil || o.Graph == nil {
		panic("diagram: NodeSearch needs Show and Graph")
	}
	// 每次打开与收起各响一次，不论宿主如何清空标志。面板随每次编辑重建，
	// 上一状态记在 state 而非此处。
	chime(&st.searchUp, o.Show)
	root = panel(296).Style(s.Overflow(s.Clip))
	ui.Show(o.Show, func() {
		root.Children(func() {
			searchHead(st, o)
			searchRows(st, o)
		})
	})
	return root
}

// searchHead 绘制查询字段行及其关闭按钮。
func searchHead(st *EditorState, o NodeSearchOptions) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(s.Width(s.Percent(100)), s.Padding(t.Space(2), t.Space(2.5)), s.Gap(t.Space(1.5)), s.Align(s.Center), s.BorderColor(s.Palette.
		Border), s.BorderWidth(0, 0, 1, 0)).
		Children(func() {
			ui.TextInput(st.Search).
				Placeholder("Search nodes…").Style(s.Grow(1), s.MinWidth(0), s.Height(26), s.Padding(0, t.Space(2)), s.Radius(t.Radius*0.6), s.Background(s.Palette.
				Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.TextColor(s.Palette.
				Text))
			x := pressFace(ui.ButtonBase().Style(s.Width(22), s.Height(22)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius*0.6), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover))).Label("×").Tooltip("close"))
			x.OnClick(func() {
				o.Show.Set(false)
				poke(st, o.Change)
			})
		})
}

// searchRows 列出最多 Limit 个标签、id 或位置匹配的节点。
func searchRows(st *EditorState, o NodeSearchOptions) {
	t := ui.Untrack(ui.Current().Theme)
	limit := o.Limit
	if limit <= 0 {
		limit = 8
	}
	ui.ScrollView().Style(s.Width(s.Percent(100)), s.MaxHeight(200)).Children(func() {
		ui.Column().Style(s.Width(s.Percent(100)), s.Padding(t.Space(1.5)), s.Gap(t.Space(0.5))).Children(func() {
			// 列表由字段中的查询决定：字段在上方且比本块长寿，故输入不会重建整块。
			// 仅行在 Dynamic 内重做，随字段写入的查询变化而更新。
			ui.Dynamic(func() {
				q := strings.ToLower(strings.TrimSpace(st.Search.Get()))
				shown := 0
				for _, n := range o.Graph.Nodes {
					if !nodeMatches(q, n) || shown >= limit {
						continue
					}
					shown++
					id := n.ID
					// id 芯片兼作行唯一可访问名称，宿主与测试可 Find 而不与画布所绘标签冲突。
					row := pressFace(ui.ButtonBase().Style(s.Width(s.Percent(100)), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius*0.6), s.Align(s.Center), s.Justify(s.SpaceBetween), s.FontSize(12), s.TextColor(s.Palette.
						Text), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).Label(nodeTitle(n)))
					row.Children(func() {
						ui.Text("id · "+id).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
					})
					row.OnClick(func() {
						st.pick(o.Graph, id)
						o.Show.Set(false)
						sound.Play(sound.Select)
						poke(st, o.Change)
					})
				}
				if shown == 0 {
					ui.Text("No matching nodes").Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
				}
			})
		})
	})
}

// nodeMatches 按标签或 id 过滤，忽略大小写，空串匹配全部。
func nodeMatches(q string, n FlowNode) bool {
	if q == "" {
		return true
	}
	return strings.Contains(strings.ToLower(n.Label), q) ||
		strings.Contains(strings.ToLower(n.ID), q)
}

// nodeTitle 无标签时退回 id，使匿名节点仍可搜索。
func nodeTitle(n FlowNode) string {
	if n.Label != "" {
		return n.Label
	}
	return n.ID
}

package flow

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DevToolsPanelOptions 调节检查浮层。
type DevToolsPanelOptions struct {
	// Graph 为摘要行提供节点计数。
	Graph *FlowGraph
	// Show 控制面板；× 按钮清空标志。
	Show *ui.Signal[bool]
	// Change 在面板关闭时运行。
	Change func()
}

// DevToolsPanel 是浮动检查器：视口、选中项、变更日志。
//
// 仅读取 editState 已有内容，不增额外簿记，也不会与画布实际绘制偏离。
func DevToolsPanel(st *EditorState, o DevToolsPanelOptions) (root ui.Element) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	if o.Show == nil {
		panic("diagram: DevToolsPanel needs Show")
	}
	root = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).PassThrough(true)
	// 每次打开与收起各响一次，不论如何关闭。卡片随每次编辑重建，
	// 上一状态记在 state 而非此处。
	chime(&st.devUp, o.Show)
	// 停靠右下：画布左上角属于节点，检查器占点击会首次就用不了拖拽。
	ui.Show(o.Show, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.End), s.Justify(s.End)).PassThrough(true).Children(func() {
			// 检查器打印上次编辑留下的内容，故在编辑器计数变化时于 Dynamic 内重做。
			ui.Dynamic(func() {
				st.following()
				card := panel(240).Style(s.Padding(t.Space(2), t.Space(2.5)), s.Margin(0, 8, 8, 0))
				card.Children(func() {
					devHead(st, o)
					devViewport(st, o)
					devLog(st)
				})
			})
		})
	})
	return root
}

// devHead 绘制标题行及其关闭按钮。
func devHead(st *EditorState, o DevToolsPanelOptions) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(s.Width(s.Percent(100)), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Text("FLOW DEVTOOLS").Style(s.FontSize(10), s.FontWeight(700), s.TextColor(s.Palette.TextMuted))
		x := pressFace(ui.ButtonBase().Style(s.Width(20), s.Height(20)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius*0.6), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(s.Palette.SurfaceHover))).Label("\u00d7").Tooltip("close devtools"))
		x.OnClick(func() {
			o.Show.Set(false)
			poke(st, o.Change)
		})
	})
}

// devViewport 打印相机数值及其所视图的规模。
func devViewport(st *EditorState, o DevToolsPanelOptions) {
	px, py := st.Pan()
	nodes, edges := 0, 0
	if o.Graph != nil {
		nodes, edges = len(o.Graph.Nodes), len(o.Graph.Edges)
	}
	ui.Textf("x %.0f  y %.0f  zoom %.2f", px, py, st.Zoom()).
		Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
	ui.Textf("%d nodes  %d edges", nodes, edges).
		Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
	sel := st.Selected()
	if sel == "" {
		sel = "none"
	}
	ui.Text("selected: "+sel).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
}

// devLog 打印最近四次编辑，新者在前，类似回滚缓冲。
func devLog(st *EditorState) {
	if len(st.Log) == 0 {
		ui.Text("Interact with the canvas…").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
		return
	}
	for i := len(st.Log) - 1; i >= 0 && i >= len(st.Log)-4; i-- {
		ev := st.Log[i]
		ui.Text("• "+ev.Kind+" "+ev.Target+" "+ev.Detail).
			Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
	}
}

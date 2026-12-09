package flow

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NodeToolbarOptions 将宿主构建的卡片锚在所选节点上方。
type NodeToolbarOptions struct {
	// Graph 定位编辑器当前选中的节点。
	Graph *FlowGraph
	// Gap 是节点顶与工具栏底边之间的 DIPs。
	Gap float32
}

// NodeToolbar 在选中节点上方浮动内容，类似 React Flow 的 NodeToolbar，
// 将透传层内缩到节点的屏幕框。
//
// 工具栏跟随相机，因为每次控件编辑都会失效并在该帧重建整棵编辑器子树，重算锚点。
func NodeToolbar(st *EditorState, o NodeToolbarOptions, content func()) (root ui.Element) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	gap := o.Gap
	if gap == 0 {
		gap = float32(t.Space(1.5))
	}
	root = ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill)).PassThrough(true)
	root.Children(func() {
		x, y, _, ok := toolbarAnchor(st, o.Graph)
		if !ok {
			return
		}
		// 锚在节点左上角并上移 gap；卡片为宿主内容，高与样式仍由宿主决定。
		ui.Box().Style(s.Position(s.Absolute), s.Left(x), s.Top(y)).Style(s.Translate(0, -gap)).Children(content)
	})
	return root
}

// toolbarAnchor 将所选节点左上角映射到画布坐标。
func toolbarAnchor(st *editState, g *FlowGraph) (x, y, w float32, ok bool) {
	if g == nil || st.sel == "" {
		return 0, 0, 0, false
	}
	i := g.nodeIndex(st.sel)
	if i < 0 {
		return 0, 0, 0, false
	}
	n := g.Nodes[i]
	if n.W == 0 {
		n.W = edNodeW
	}
	a := st.cam.ToScreen(Pt{X: n.X, Y: n.Y})
	return float32(a.X), float32(a.Y), float32(n.W * st.cam.Zoom), true
}

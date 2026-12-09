package flow

import (
	"github.com/egoist/mygo/ui"
)

// editState 在帧间保存相机与手势。导出的一半供浮动控件读写；
// 私有的一半仅属 NodeEditor 内的指针手势。
type editState struct {
	cam      Camera
	sel      string
	also     []string
	drag     int
	link     int
	linkPort int
	panning  bool
	moved    bool
	last     Pt
	origin   Pt

	// Search 以 signal 保存 NodeSearch 查询文本，字段写入、匹配列表跟随。
	Search *ui.Signal[string]
	// edits 计数画布与面板构建所依据的变更：1.0 视图只运行一次，相机移动在此声明。
	edits *ui.Signal[int]
	// Log 为 DevToolsPanel 记录最近编辑，新者在后。
	Log []EditorChange
	// vw、vh 缓存 Draw 时测得的画布视口。
	vw, vh float64
	// searchUp、devUp 记住浮动面板上次是否展开。面板随每次编辑重建，
	// 收起声不能由面板自身记忆。
	searchUp bool
	devUp    bool
}

// changed 声明编辑器自行移动，从而再次构建其上画布与面板。
func (st *editState) changed() {
	st.edits.Set(st.edits.Peek() + 1)
}

// following 是编辑器各部分构建时读取的计数，使其显示上次编辑留下的状态。
func (st *editState) following() int { return st.edits.Get() }

// EditorChange 是编辑器变更日志的一条。
type EditorChange struct {
	// Kind 为动作："add"、"link"、"move"、"undo"…
	Kind string
	// Target 命名动作触及的节点或边。
	Target string
	// Detail 带短可读尾巴。
	Detail string
}

// Zoom 报告当前相机缩放。
func (s *editState) Zoom() float64 { return s.cam.Zoom }

// Pan 报告当前屏幕空间平移。
func (s *editState) Pan() (x, y float64) { return s.cam.Pan.X, s.cam.Pan.Y }

// Selected 是编辑器高亮的节点 id，或 ""。
func (s *editState) Selected() string { return s.sel }

// SelectedNodes 列出整组选中，主选在前。单击保持一项；shift 点击扩充。
func (s *editState) SelectedNodes() []string {
	if s.sel == "" {
		return append([]string(nil), s.also...)
	}
	return append([]string{s.sel}, s.also...)
}

// isSelected 报告 id 是否为主选或追加成员。
func (s *editState) isSelected(id string) bool {
	if id == "" || id == s.sel {
		return id != ""
	}
	for _, x := range s.also {
		if x == id {
			return true
		}
	}
	return false
}

// SelectNode 将 id 设为选中，additive 时切换其成员资格。主槽保持占用，工具栏仍有锚点。
func (s *editState) SelectNode(g *FlowGraph, id string, additive bool) {
	if id == "" {
		return
	}
	if !additive {
		s.sel, s.also = id, nil
		s.center(g, id)
		return
	}
	if s.sel == "" {
		s.sel = id
		return
	}
	if s.sel == id {
		if len(s.also) > 0 {
			s.sel, s.also = s.also[0], s.also[1:]
		} else {
			s.sel = ""
		}
		return
	}
	for i, x := range s.also {
		if x == id {
			s.also = append(s.also[:i], s.also[i+1:]...)
			return
		}
	}
	s.also = append(s.also, id)
}

// ClearSelection 清空整组选中。
func (s *editState) ClearSelection() { s.sel, s.also = "", nil }

// zoomBy 绕缓存视口中心缩放并保持在允许带内。
func (s *editState) zoomBy(factor float64) {
	s.cam = clampZoom(s.cam.ZoomAt(factor, Pt{X: s.vw / 2, Y: s.vh / 2}))
}

// setZoom 绕视口中心缩放到精确级别。
func (s *editState) setZoom(want float64) {
	s.cam = clampZoom(s.cam.ZoomTo(want, s.vw, s.vh))
}

// pick 为编辑器选中节点并重新居中，同搜索所做。
func (s *editState) pick(g *FlowGraph, id string) {
	s.sel, s.also = id, nil
	s.center(g, id)
	s.note("select", id, "focused from panel")
}

// fit 将整图框入视口并留余量。
func (s *editState) fit(g *FlowGraph) {
	if len(g.Nodes) == 0 || s.vw <= 0 {
		return
	}
	lo, hi := bbox(g)
	s.cam = clampZoom(s.cam.Fit(lo, hi, s.vw, s.vh, 24))
}

// center 平移使节点位于视口中心。
func (s *editState) center(g *FlowGraph, id string) {
	i := g.nodeIndex(id)
	if i < 0 || s.vw <= 0 {
		return
	}
	n := g.Nodes[i]
	s.cam = s.cam.CenterOn(Pt{X: n.X + n.W/2, Y: n.Y + n.H/2}, s.vw, s.vh)
}

// note 追加变更日志项，像回滚一样保留最近 64 条。
func (s *editState) note(kind, target, detail string) {
	s.Log = append(s.Log, EditorChange{Kind: kind, Target: target, Detail: detail})
	if len(s.Log) > 64 {
		s.Log = s.Log[len(s.Log)-64:]
	}
}

// newEditState 是单一编辑器的相机与手势，随编辑器创建：1.0 组件自持状态，
// 与元素同寿，画布旁浮动面板共享之。
func newEditState() *editState {
	return &editState{
		cam:      Default(),
		drag:     -1,
		link:     -1,
		linkPort: -1,
		Search:   ui.NewSignal(""),
		edits:    ui.NewSignal[int](0),
	}
}

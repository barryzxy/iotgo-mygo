package flow

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
)

// FlowNode 是世界空间中的一个框。
type FlowNode struct {
	// ID 稳定且唯一；端口按它连线。
	ID string
	// Label 为框内绘制文字。
	Label string
	// X、Y 为世界左上角；W、H 为尺寸。
	X, Y, W, H float64
	// In、Out 为节点提供入、出端口。
	In, Out bool
	// Status 为节点实时状态；Neutral 不画指示器。
	Status theme.Status
	// Busy 标记 Status 仍在运行，圆点加环。
	Busy bool
	// Ports 若设置则以选定侧面的命名 socket 取代 In/Out；空则保留左进右出。
	Ports []Socket
	// Variant 设节点视觉角色；Base 为普通框。
	Variant NodeVariant
	// Subtitle 为标签下较暗第二行。
	Subtitle string
	// Accent 给节点面上色；零值继承 surface。
	Accent style.Color
	// Fields 为标签下可选的标签/值行。
	Fields []NodeField
}

// PortSide 命名 socket 所在节点边。即画面的 Side：socket 与连线端以同法接边，
// 两枚举同序，一名两用。画面另有 SideCenter，socket 不用。
type PortSide = Side

// PortKind 为 socket 方向。
type PortKind int

// 两种 socket 方向。
const (
	PortInput PortKind = iota
	PortOutput
)

// Port 是节点边上的一种连接 socket；边以 ID 引用它。
type Socket struct {
	// ID 在节点内唯一，由 FlowEdge 端引用。
	ID string
	// Kind 标输入或输出 socket。
	Kind PortKind
	// Side 为 socket 所在节点边。
	Side PortSide
}

// NodeVariant 选择节点视觉角色。
type NodeVariant int

// 编辑器绘制的节点角色。NodeGroup 为半透明底，衬在其他节点后；
// NodeAnnotation 为无边注记无 socket；二者跳过普通框 chrome。
const (
	NodeBase NodeVariant = iota
	NodeGroup
	NodeAnnotation
)

// NodeField 是节点体内一行标签/值。
type NodeField struct {
	Label string
	Value string
}

// FlowEdge 将一节点输出连到另一输入。Label 为边中点可选药丸文字（DataEdge）。
// Color 给描边上色；零值继承编辑器边色。SourcePort、TargetPort 命名所连 socket；
// 空则用节点默认出/入及旧式 In/Out。Animated 沿边发送运动数据包，同 React Flow。
type FlowEdge struct {
	From, To   string
	Label      string
	Color      style.Color
	SourcePort string
	TargetPort string
	Animated   bool
}

// flowSnapshot 是图的一次可撤销副本。
type flowSnapshot struct {
	nodes []FlowNode
	edges []FlowEdge
}

// FlowGraph 是可编辑节点图；每编辑器持有一份。
type FlowGraph struct {
	Nodes []FlowNode
	Edges []FlowEdge
	hist  *History[flowSnapshot]
}

// clone 将图拷入撤销快照，深拷贝各节点 Ports，以免后续编辑别名化已存状态。
func (g *FlowGraph) clone() flowSnapshot {
	return flowSnapshot{
		nodes: copyNodes(g.Nodes),
		edges: append([]FlowEdge(nil), g.Edges...),
	}
}

// apply 将快照恢复到活动切片，再次深拷贝 Ports。
func (g *FlowGraph) apply(s flowSnapshot) {
	g.Nodes = copyNodes(s.nodes)
	g.Edges = append([]FlowEdge(nil), s.edges...)
}

// copyNodes 克隆节点切片而不共享 port 或 field 数组。
func copyNodes(src []FlowNode) []FlowNode {
	out := make([]FlowNode, len(src))
	for i, n := range src {
		n.Ports = append([]Socket(nil), n.Ports...)
		n.Fields = append([]NodeField(nil), n.Fields...)
		out[i] = n
	}
	return out
}

// Reset 以当前图为种子启动新撤销栈。
func (g *FlowGraph) Reset(limit int) {
	g.hist = NewHistory[flowSnapshot](limit)
	g.hist.Push(g.clone())
}

// Commit 将当前图记录为可撤销状态。
func (g *FlowGraph) Commit() {
	if g.hist == nil {
		g.Reset(DefaultHistory)
		return
	}
	if g.hist.Current().equal(g.clone()) {
		return
	}
	g.hist.Push(g.clone())
}

// equal 报告两快照是否持同一图。FlowNode 现含 Ports 切片，不可用 ==，改逐字段比。
func (s flowSnapshot) equal(o flowSnapshot) bool {
	if len(s.nodes) != len(o.nodes) || len(s.edges) != len(o.edges) {
		return false
	}
	for i := range s.nodes {
		if !s.nodes[i].equal(o.nodes[i]) {
			return false
		}
	}
	for i := range s.edges {
		if s.edges[i] != o.edges[i] {
			return false
		}
	}
	return true
}

// equal 逐字段比较两节点及其 socket 与行。
func (a FlowNode) equal(b FlowNode) bool {
	if a.ID != b.ID || a.Label != b.Label || a.X != b.X || a.Y != b.Y ||
		a.W != b.W || a.H != b.H || a.In != b.In || a.Out != b.Out ||
		a.Status != b.Status || a.Busy != b.Busy || a.Variant != b.Variant ||
		a.Subtitle != b.Subtitle || a.Accent != b.Accent ||
		len(a.Ports) != len(b.Ports) || len(a.Fields) != len(b.Fields) {
		return false
	}
	for i := range a.Ports {
		if a.Ports[i] != b.Ports[i] {
			return false
		}
	}
	for i := range a.Fields {
		if a.Fields[i] != b.Fields[i] {
			return false
		}
	}
	return true
}

// Undo 将图回退一步编辑并报告是否成功。
func (g *FlowGraph) Undo() bool {
	if g.hist == nil || !g.hist.CanUndo() {
		return false
	}
	g.apply(g.hist.Undo())
	return true
}

// Redo 重新应用一步回滚编辑并报告是否成功。
func (g *FlowGraph) Redo() bool {
	if g.hist == nil || !g.hist.CanRedo() {
		return false
	}
	g.apply(g.hist.Redo())
	return true
}

// AutoLayout 将节点重排到拓扑秩并记录编辑。
//
// 借用 tier-1 flow 定秩器，使几何在无 live 编辑器时可测；默认尺寸代替宿主未量的节点。
func (g *FlowGraph) AutoLayout(dir LayoutDir) {
	if len(g.Nodes) == 0 {
		return
	}
	boxes := make([]LayoutBox, len(g.Nodes))
	for i, n := range g.Nodes {
		w, h := n.W, n.H
		if w == 0 {
			w = edNodeW
		}
		if h == 0 {
			h = edNodeH
		}
		boxes[i] = LayoutBox{ID: n.ID, W: w, H: h}
	}
	edges := make([][2]string, len(g.Edges))
	for i, e := range g.Edges {
		edges[i] = [2]string{e.From, e.To}
	}
	pos := AutoLayout(dir, boxes, edges, 96, 42)
	for i := range g.Nodes {
		if p, ok := pos[g.Nodes[i].ID]; ok {
			g.Nodes[i].X, g.Nodes[i].Y = p.X, p.Y
		}
	}
	g.Commit()
}

// nodeIndex 返回 id 的位置，或 -1。
func (g *FlowGraph) nodeIndex(id string) int {
	for i := range g.Nodes {
		if g.Nodes[i].ID == id {
			return i
		}
	}
	return -1
}

// AddNode 追加框并返回是否为新节点。
func (g *FlowGraph) AddNode(n FlowNode) bool {
	if n.ID == "" || g.nodeIndex(n.ID) >= 0 {
		return false
	}
	g.Nodes = append(g.Nodes, n)
	return true
}

// Link 添加无标签边，除非自环或重复。
func (g *FlowGraph) Link(from, to string) bool {
	return g.Connect(FlowEdge{From: from, To: to})
}

// LinkLabel 添加带中点标签的边，去重规则同 Link。
func (g *FlowGraph) LinkLabel(from, to, label string) bool {
	return g.Connect(FlowEdge{From: from, To: to, Label: label})
}

// LinkPorts 在两端节点的命名 socket 间添加边。
func (g *FlowGraph) LinkPorts(from, fromPort, to, toPort string) bool {
	return g.Connect(FlowEdge{From: from, SourcePort: fromPort, To: to, TargetPort: toPort})
}

// Connect 追加边，除非自环、悬空或重复同端同口。其他 link 辅助均以此为准。
func (g *FlowGraph) Connect(e FlowEdge) bool {
	if e.From == e.To || g.nodeIndex(e.From) < 0 || g.nodeIndex(e.To) < 0 {
		return false
	}
	for _, x := range g.Edges {
		if x.From == e.From && x.To == e.To &&
			x.SourcePort == e.SourcePort && x.TargetPort == e.TargetPort {
			return false
		}
	}
	g.Edges = append(g.Edges, e)
	return true
}

// portOut 返回节点输出端口的世界坐标。
func (g *FlowGraph) portOut(i int) Pt {
	n := g.Nodes[i]
	return Pt{X: n.X + n.W, Y: n.Y + n.H/2}
}

// portIn 返回节点输入端口的世界坐标。
func (g *FlowGraph) portIn(i int) Pt {
	n := g.Nodes[i]
	return Pt{X: n.X, Y: n.Y + n.H/2}
}

// sidePoint 返回节点在给定 socket 侧面的世界点。
func sidePoint(n FlowNode, side PortSide) Pt {
	switch side {
	case SideTop:
		return Pt{X: n.X + n.W/2, Y: n.Y}
	case SideBottom:
		return Pt{X: n.X + n.W/2, Y: n.Y + n.H}
	case SideRight:
		return Pt{X: n.X + n.W, Y: n.Y + n.H/2}
	default:
		return Pt{X: n.X, Y: n.Y + n.H/2}
	}
}

// portAt 返回节点该侧面 socket 点的世界坐标。
func (g *FlowGraph) portAt(i int, side PortSide) Pt {
	return sidePoint(g.Nodes[i], side)
}

// findPort 按 ID 找 socket，否则该 kind 的第一个；节点无 Ports 时 ok 为 false，调用方退回 In/Out。
func (g *FlowGraph) findPort(i int, id string, kind PortKind) (Pt, bool) {
	if i < 0 || i >= len(g.Nodes) {
		return Pt{}, false
	}
	n := g.Nodes[i]
	if len(n.Ports) == 0 {
		return Pt{}, false
	}
	for _, p := range n.Ports {
		if (id != "" && p.ID == id) || (id == "" && p.Kind == kind) {
			return sidePoint(n, p.Side), true
		}
	}
	return Pt{}, false
}

// edgePorts 解析边的两端；缺 port 时用旧式 In/Out。
func (g *FlowGraph) edgePorts(a, b int, src, dst string) (Pt, Pt) {
	from, ok := g.findPort(a, src, PortOutput)
	if !ok {
		from = g.portOut(a)
	}
	to, ok := g.findPort(b, dst, PortInput)
	if !ok {
		to = g.portIn(b)
	}
	return from, to
}

// hasInput 报告节点能否接收连线：旧式 In 或任一输入 socket。
func (g *FlowGraph) hasInput(i int) bool {
	if i < 0 || i >= len(g.Nodes) {
		return false
	}
	n := g.Nodes[i]
	if len(n.Ports) == 0 {
		return n.In
	}
	for _, p := range n.Ports {
		if p.Kind == PortInput {
			return true
		}
	}
	return false
}

// portID 命名抓取的 socket，旧式把手为空串。
func (g *FlowGraph) portID(node, port int) string {
	if node < 0 || node >= len(g.Nodes) ||
		port < 0 || port >= len(g.Nodes[node].Ports) {
		return ""
	}
	return g.Nodes[node].Ports[port].ID
}

// hit 返回框含 p 的节点索引，或 -1。
func (g *FlowGraph) hit(p Pt) int {
	for i, n := range g.Nodes {
		lo := Pt{X: n.X, Y: n.Y}
		hi := Pt{X: n.X + n.W, Y: n.Y + n.H}
		if InRect(p, lo, hi) {
			return i
		}
	}
	return -1
}

// hitPort 找 p 附近的 socket，返回节点、socket 索引（旧式 In/Out 为 -1）及是否输出。
func (g *FlowGraph) hitPort(p Pt, r float64) (node, port int, out bool) {
	for i, n := range g.Nodes {
		if len(n.Ports) == 0 {
			if n.Out && dist(p, g.portOut(i)) <= r {
				return i, -1, true
			}
			if n.In && dist(p, g.portIn(i)) <= r {
				return i, -1, false
			}
			continue
		}
		for j, pt := range n.Ports {
			if dist(p, sidePoint(n, pt.Side)) <= r {
				return i, j, pt.Kind == PortOutput
			}
		}
	}
	return -1, -1, false
}

// dist 为两世界点之间的距离。
func dist(a, b Pt) float64 {
	return math.Hypot(a.X-b.X, a.Y-b.Y)
}

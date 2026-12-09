package flow

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// twoNodes 返回含两个可连线框的图。
func twoNodes() *FlowGraph {
	return &FlowGraph{Nodes: []FlowNode{
		{ID: "a", X: 0, Y: 0, W: 100, H: 40, In: true, Out: true},
		{ID: "b", X: 300, Y: 0, W: 100, H: 40, In: true, Out: true},
	}}
}

// TestFlowGraphUndoRedo 验 Undo 恢复已提交移动，Redo 重放。
func TestFlowGraphUndoRedo(t *testing.T) {
	g := twoNodes()
	g.Reset(10)
	g.Nodes[0].X = 50
	g.Commit()
	if !g.Undo() || g.Nodes[0].X != 0 {
		t.Fatalf("undo move gave x=%v", g.Nodes[0].X)
	}
	if !g.Redo() || g.Nodes[0].X != 50 {
		t.Fatalf("redo move gave x=%v", g.Nodes[0].X)
	}
}

// TestFlowGraphStatusUndoable 验状态变更记入快照且 Undo 可恢复；
// 覆盖 flowSnapshot.equal 对 FlowNode 整值比较。
func TestFlowGraphStatusUndoable(t *testing.T) {
	g := twoNodes()
	g.Reset(10)
	g.Nodes[0].Status = theme.StatusSuccess
	g.Commit()
	g.Nodes[0].Status = theme.StatusDanger
	g.Commit()
	if !g.Undo() || g.Nodes[0].Status != theme.StatusSuccess {
		t.Fatalf("undo status gave %v, want success", g.Nodes[0].Status)
	}
}

// TestFlowGraphCommitDedup 验与上次相同的状态 Commit 不入栈。
func TestFlowGraphCommitDedup(t *testing.T) {
	g := twoNodes()
	g.Reset(10)
	g.Commit()
	if g.hist.CanUndo() {
		t.Fatalf("empty commit grew the undo stack")
	}
}

// TestFlowGraphLink 验 Link 拒绝自环、未知端与重复边。
func TestFlowGraphLink(t *testing.T) {
	g := twoNodes()
	if !g.Link("a", "b") {
		t.Fatalf("first link rejected")
	}
	if g.Link("a", "b") || g.Link("a", "a") || g.Link("a", "zz") {
		t.Errorf("bad link accepted")
	}
	if len(g.Edges) != 1 {
		t.Fatalf("edges = %d, want 1", len(g.Edges))
	}
}

// TestFlowGraphLinkLabel 验 LinkLabel 存中点标签且仍按端点去重。
func TestFlowGraphLinkLabel(t *testing.T) {
	g := twoNodes()
	if !g.LinkLabel("a", "b", "auth") {
		t.Fatalf("labeled link rejected")
	}
	if g.LinkLabel("a", "b", "x") || g.Edges[0].Label != "auth" {
		t.Errorf("label rules wrong: %+v", g.Edges)
	}
	if !g.Link("b", "a") || g.Edges[1].Label != "" {
		t.Errorf("plain link should carry an empty label")
	}
}

// TestFlowGraphHit 验 hit 只在框内命中节点。
func TestFlowGraphHit(t *testing.T) {
	g := twoNodes()
	if g.hit(Pt{X: 5, Y: 5}) != 0 || g.hit(Pt{X: 250, Y: 5}) != -1 {
		t.Errorf("hit wrong for box and gap")
	}
}

// TestFlowGraphHitPort 验 hitPort 在输出端口附近命中。
func TestFlowGraphHitPort(t *testing.T) {
	g := twoNodes()
	i, port, out := g.hitPort(Pt{X: 102, Y: 20}, 12)
	if i != 0 || port != -1 || !out {
		t.Fatalf("hitPort = %d,%d,%v, want 0,-1,true", i, port, out)
	}
}

// multiNode 返回节点带多侧命名 socket 的图。
func multiNode() *FlowGraph {
	return &FlowGraph{Nodes: []FlowNode{
		{ID: "a", X: 0, Y: 0, W: 100, H: 40, Ports: []Socket{
			{ID: "in", Kind: PortInput, Side: SideLeft},
			{ID: "outT", Kind: PortOutput, Side: SideTop},
			{ID: "outB", Kind: PortOutput, Side: SideBottom},
		}},
		{ID: "b", X: 0, Y: 200, W: 100, H: 40, Ports: []Socket{
			{ID: "in", Kind: PortInput, Side: SideTop},
		}},
	}}
}

// TestFlowGraphHitPortIndexed 验 hitPort 返回多端口节点顶侧输出索引。
func TestFlowGraphHitPortIndexed(t *testing.T) {
	g := multiNode()
	i, port, out := g.hitPort(Pt{X: 50, Y: 0}, 12)
	if i != 0 || port != 1 || !out {
		t.Fatalf("hitPort = %d,%d,%v, want 0,1,true", i, port, out)
	}
}

// TestFlowGraphConnectByPort 验 Connect 按端与端口去重，不同 socket 可各连一条。
func TestFlowGraphConnectByPort(t *testing.T) {
	g := multiNode()
	if !g.LinkPorts("a", "outT", "b", "in") {
		t.Fatalf("first port link rejected")
	}
	if g.LinkPorts("a", "outT", "b", "in") {
		t.Errorf("duplicate port link accepted")
	}
	if !g.LinkPorts("a", "outB", "b", "in") {
		t.Errorf("different source socket should link")
	}
}

// TestFlowGraphFieldsUndoable 验改 Fields 可撤销且不与快照别名共享。
func TestFlowGraphFieldsUndoable(t *testing.T) {
	g := twoNodes()
	g.Reset(10)
	g.Nodes[0].Fields = []NodeField{{Label: "rows", Value: "1"}}
	g.Commit()
	g.Nodes[0].Fields[0].Value = "2"
	g.Commit()
	if !g.Undo() || g.Nodes[0].Fields[0].Value != "1" {
		t.Fatalf("undo fields = %v, want 1", g.Nodes[0].Fields[0].Value)
	}
}

// TestFlowGraphPortsUndoable 验改 Ports 可撤销且不与快照别名共享。
func TestFlowGraphPortsUndoable(t *testing.T) {
	g := multiNode()
	g.Reset(10)
	g.Nodes[0].Ports = append(g.Nodes[0].Ports, Socket{ID: "x", Kind: PortOutput, Side: SideRight})
	g.Commit()
	if len(g.Nodes[0].Ports) != 4 {
		t.Fatalf("after add ports = %d, want 4", len(g.Nodes[0].Ports))
	}
	if !g.Undo() || len(g.Nodes[0].Ports) != 3 {
		t.Fatalf("undo ports = %d, want 3", len(g.Nodes[0].Ports))
	}
}

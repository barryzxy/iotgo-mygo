package flow

import "testing"

// TestRemoveNodesDropsTouchingEdges 验删节点时连着它的边一起走，计数只算真存在
// 且去重过的节点。
func TestRemoveNodesDropsTouchingEdges(t *testing.T) {
	g := &FlowGraph{}
	for _, id := range []string{"a", "b", "c"} {
		g.AddNode(FlowNode{ID: id})
	}
	g.Link("a", "b")
	g.Link("b", "c")
	if n := g.RemoveNodes([]string{"b", "b", "ghost"}); n != 1 {
		t.Fatalf("报删 %d 个，想要 1", n)
	}
	if len(g.Nodes) != 2 || len(g.Edges) != 0 {
		t.Fatalf("剩 %d 节点 %d 边，想要 2 0", len(g.Nodes), len(g.Edges))
	}
}

// TestDuplicateNodesClonesInternalEdges 验复制节点得到新唯一 ID，且两端都在复制集
// 里的边跟着重连到副本。
func TestDuplicateNodesClonesInternalEdges(t *testing.T) {
	g := &FlowGraph{}
	for _, id := range []string{"a", "b", "c"} {
		g.AddNode(FlowNode{ID: id})
	}
	g.Link("a", "b")
	g.Link("b", "c")
	ids := g.DuplicateNodes([]string{"a", "b"}, 10, 10)
	if len(ids) != 2 {
		t.Fatalf("复制出 %d 个，想要 2", len(ids))
	}
	if g.nodeIndex(ids[0]) < 0 || ids[0] == "a" {
		t.Fatalf("副本 ID 没腾出来：%v", ids)
	}
	if len(g.Nodes) != 5 || len(g.Edges) != 3 {
		t.Fatalf("共 %d 节点 %d 边，想要 5 3", len(g.Nodes), len(g.Edges))
	}
	found := false
	for _, e := range g.Edges {
		if e.From == ids[0] && e.To == ids[1] {
			found = true
		}
	}
	if !found {
		t.Errorf("a→b 的边没跟着复制：%+v", g.Edges)
	}
}

// TestSelectNodeAdditiveSet 验点选替换整组、加选把成员进出集合，SelectedNodes
// 始终主选在前。
func TestSelectNodeAdditiveSet(t *testing.T) {
	g := &FlowGraph{}
	for _, id := range []string{"a", "b"} {
		g.AddNode(FlowNode{ID: id})
	}
	st := &editState{cam: Default(), drag: -1, link: -1, linkPort: -1}

	st.SelectNode(g, "a", false)
	st.SelectNode(g, "b", true)
	if got := st.SelectedNodes(); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("加选后选中集 %v，想要 [a b]", got)
	}
	if !st.isSelected("a") || !st.isSelected("b") || st.isSelected("z") {
		t.Fatal("isSelected 判定与实际选中集不符")
	}
	st.SelectNode(g, "b", true)
	if len(st.SelectedNodes()) != 1 {
		t.Fatalf("再次加选应把 b 移出，剩 %v", st.SelectedNodes())
	}
	st.ClearSelection()
	if len(st.SelectedNodes()) != 0 {
		t.Fatalf("清空后还剩 %v", st.SelectedNodes())
	}
}

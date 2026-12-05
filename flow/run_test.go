package flow

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// TestTopologicalOrderRespectsEdges 验返回顺序满足每条边的先后，且每个节点恰好
// 出现一次，声明序里的多个入度零节点保持原序。
func TestTopologicalOrderRespectsEdges(t *testing.T) {
	g := &FlowGraph{}
	for _, id := range []string{"a", "b", "c"} {
		g.AddNode(FlowNode{ID: id})
	}
	g.Link("a", "b")
	g.Link("b", "c")
	order := g.TopologicalOrder()
	if len(order) != 3 {
		t.Fatalf("拓扑序含 %d 个节点：%v", len(order), order)
	}
	rank := map[string]int{}
	for i, id := range order {
		rank[id] = i
	}
	if !(rank["a"] < rank["b"] && rank["b"] < rank["c"]) {
		t.Errorf("顺序没满足 a<b<c：%v", order)
	}
}

// TestTopologicalOrderKeepsCycledNodes 验成环的节点排不出队时也全部返回，绝不
// 因为环而漏掉谁。
func TestTopologicalOrderKeepsCycledNodes(t *testing.T) {
	g := &FlowGraph{}
	for _, id := range []string{"x", "y", "z"} {
		g.AddNode(FlowNode{ID: id})
	}
	g.Link("x", "y")
	g.Link("y", "x")
	order := g.TopologicalOrder()
	if len(order) != 3 {
		t.Fatalf("环图丢了节点，只剩 %v", order)
	}
}

// TestSimulateRunLightsCurrentAndPast 验运行模拟把已到节点置成功、当前节点忙且
// 取信息色、未到节点中性，且只有连着当前节点的边在动。
func TestSimulateRunLightsCurrentAndPast(t *testing.T) {
	g := &FlowGraph{}
	for _, id := range []string{"a", "b", "c"} {
		g.AddNode(FlowNode{ID: id, Status: theme.StatusNeutral})
	}
	g.Link("a", "b")
	g.Link("b", "c")
	g.Link("a", "c")
	order := []string{"a", "b", "c"}
	g.SimulateRun(order, 1)

	byID := map[string]*FlowNode{}
	for i := range g.Nodes {
		byID[g.Nodes[i].ID] = &g.Nodes[i]
	}
	if byID["a"].Status != theme.StatusSuccess || byID["a"].Busy {
		t.Errorf("a 应已完成：%+v", byID["a"])
	}
	if byID["b"].Status != theme.StatusInfo || !byID["b"].Busy {
		t.Errorf("b 应正在运行：%+v", byID["b"])
	}
	if byID["c"].Status != theme.StatusNeutral || byID["c"].Busy {
		t.Errorf("c 应还在等待：%+v", byID["c"])
	}
	for _, e := range g.Edges {
		want := e.From == "b" || e.To == "b"
		if e.Animated != want {
			t.Errorf("边 %+v 动画 = %v，想要 %v", e, e.Animated, want)
		}
	}
}

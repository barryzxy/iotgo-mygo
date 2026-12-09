package flow

import (
	"sort"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// TopologicalOrder 按拓扑顺序列出节点 ID，使每条边朝前。
// 从入度为零的节点按声明顺序运行 Kahn 算法，结果稳定。
// 困在环中的节点永不排空，最后按排序追加；
// 答案中每个节点恰好出现一次。
func (g *FlowGraph) TopologicalOrder() []string {
	pos := make(map[string]int, len(g.Nodes))
	for i, n := range g.Nodes {
		pos[n.ID] = i
	}
	indeg := make([]int, len(g.Nodes))
	adj := make([][]int, len(g.Nodes))
	seen := make(map[[2]int]bool, len(g.Edges))
	for _, e := range g.Edges {
		from, ok1 := pos[e.From]
		to, ok2 := pos[e.To]
		if !ok1 || !ok2 || from == to {
			continue
		}
		if k := [2]int{from, to}; seen[k] {
			continue
		} else {
			seen[k] = true
		}
		adj[from] = append(adj[from], to)
		indeg[to]++
	}
	queue := make([]int, 0, len(g.Nodes))
	for i := range g.Nodes {
		if indeg[i] == 0 {
			queue = append(queue, i)
		}
	}
	order := make([]string, 0, len(g.Nodes))
	for head := 0; head < len(queue); head++ {
		n := queue[head]
		order = append(order, g.Nodes[n].ID)
		for _, m := range adj[n] {
			indeg[m]--
			if indeg[m] == 0 {
				queue = append(queue, m)
			}
		}
	}
	if len(order) < len(g.Nodes) {
		done := make(map[string]bool, len(order))
		for _, id := range order {
			done[id] = true
		}
		rest := make([]string, 0, len(g.Nodes)-len(order))
		for _, n := range g.Nodes {
			if !done[n.ID] {
				rest = append(rest, n.ID)
			}
		}
		sort.Strings(rest)
		order = append(order, rest...)
	}
	return order
}

// SimulateRun 按拓扑顺序绘制工作流运行的一帧。
// step 之前的节点为 success，处于 step 的在运行（info 且 Busy，圆点环动），
// 更晚或未入序的等待 neutral。触及运行节点的边做动画。
// 仅改呈现，不碰撤销栈。
func (g *FlowGraph) SimulateRun(order []string, step int) {
	rank := make(map[string]int, len(order))
	for i, id := range order {
		rank[id] = i
	}
	running := ""
	if step >= 0 && step < len(order) {
		running = order[step]
	}
	for i := range g.Nodes {
		n := &g.Nodes[i]
		n.Busy = false
		r, ok := rank[n.ID]
		switch {
		case !ok, r > step:
			n.Status = theme.StatusNeutral
		case r == step:
			n.Status = theme.StatusInfo
			n.Busy = true
		default:
			n.Status = theme.StatusSuccess
		}
	}
	for i := range g.Edges {
		e := &g.Edges[i]
		e.Animated = running != "" && (e.From == running || e.To == running)
	}
}

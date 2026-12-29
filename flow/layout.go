package flow

import "sort"

// LayoutDir 选择图秩沿哪根轴推进。
type LayoutDir int

// AutoLayout 可沿两个方向展开图。
const (
	// LayoutLR 秩自左向右推进；默认。
	LayoutLR LayoutDir = iota
	// LayoutTB 秩自上向下推进。
	LayoutTB
)

// LayoutBox 是 AutoLayout 放置单个节点所需的最小几何。
type LayoutBox struct {
	// ID 标识节点，供边引用且调用方映射回去。
	ID string
	// W、H 为框尺寸，用于堆叠秩且互不重叠。
	W, H float64
}

// AutoLayout 按拓扑给框定秩，再按重心排序各秩以减少边交叉，
// 并返回每个节点的世界左上角。调用方传入秩间与秩内间距（世界单位）。
//
// 扫描为 Kahn 最长路径；困在环中的节点接在其已访问父节点之后，
// 图非 DAG 时也不丢框。
func AutoLayout(dir LayoutDir, boxes []LayoutBox, edges [][2]string, rankGap, nodeGap float64) map[string]Pt {
	pos := make(map[string]Pt, len(boxes))
	if len(boxes) == 0 {
		return pos
	}

	known := make(map[string]bool, len(boxes))
	order := make(map[string]int, len(boxes))
	inDeg := make(map[string]int, len(boxes))
	adj := make(map[string][]string, len(boxes))
	parents := make(map[string][]string, len(boxes))
	for i, b := range boxes {
		known[b.ID] = true
		order[b.ID] = i
		inDeg[b.ID] = 0
	}
	for _, e := range edges {
		if !known[e[0]] || !known[e[1]] || e[0] == e[1] {
			continue
		}
		adj[e[0]] = append(adj[e[0]], e[1])
		parents[e[1]] = append(parents[e[1]], e[0])
		inDeg[e[1]]++
	}

	// Kahn 扫描的最长路径秩；队列入度为零的种子。
	rank := make(map[string]int, len(boxes))
	queue := make([]string, 0, len(boxes))
	for _, b := range boxes {
		if inDeg[b.ID] == 0 {
			queue = append(queue, b.ID)
		}
	}
	visited := make(map[string]bool, len(boxes))
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		visited[cur] = true
		for _, nxt := range adj[cur] {
			if rank[cur]+1 > rank[nxt] {
				rank[nxt] = rank[cur] + 1
			}
			inDeg[nxt]--
			if inDeg[nxt] == 0 {
				queue = append(queue, nxt)
			}
		}
	}
	// 环上剩余成员排在已访问父节点之后。
	for _, b := range boxes {
		if visited[b.ID] {
			continue
		}
		best := 0
		for _, p := range parents[b.ID] {
			if visited[p] && rank[p]+1 > best {
				best = rank[p] + 1
			}
		}
		rank[b.ID] = best
	}

	maxRank := 0
	layers := make(map[int][]LayoutBox, len(boxes))
	for _, b := range boxes {
		if rank[b.ID] > maxRank {
			maxRank = rank[b.ID]
		}
		layers[rank[b.ID]] = append(layers[rank[b.ID]], b)
	}

	// 重心遍按父节点平均槽位排序各秩。
	slot := make(map[string]float64, len(boxes))
	for r := 0; r <= maxRank; r++ {
		layer := layers[r]
		sort.SliceStable(layer, func(i, j int) bool {
			bi := barycenter(parents[layer[i].ID], slot, float64(order[layer[i].ID]))
			bj := barycenter(parents[layer[j].ID], slot, float64(order[layer[j].ID]))
			if bi != bj {
				return bi < bj
			}
			return order[layer[i].ID] < order[layer[j].ID]
		})
		for idx, b := range layer {
			slot[b.ID] = float64(idx)
		}
		layers[r] = layer
	}

	// 沿所选轴放置秩，横向居中各秩。
	//
	// spanOf 返回一个框在交叉轴（秩内堆叠的那根）与推进轴（秩与秩之间的那根）上的
	// 尺度：LayoutLR 沿 X 推进，所以交叉轴是 Y、取高度；LayoutTB 反之。两根轴一度写反，
	// 窄高的框在同一个秩里叠成一块，而秩只按高度推进；两处各自判一次 dir 正是它漂移的
	// 原因，所以只留这一个来源。
	spanOf := func(b LayoutBox) (span, depth float64) {
		if dir == LayoutTB {
			return b.W, b.H
		}
		return b.H, b.W
	}
	along := 60.0
	for r := 0; r <= maxRank; r++ {
		layer := layers[r]
		if len(layer) == 0 {
			continue
		}
		var depthMax, spanTotal float64
		for i, b := range layer {
			span, depth := spanOf(b)
			if depth > depthMax {
				depthMax = depth
			}
			spanTotal += span
			if i > 0 {
				spanTotal += nodeGap
			}
		}
		cur := -spanTotal * 0.5
		for _, b := range layer {
			span, _ := spanOf(b)
			if dir == LayoutLR {
				pos[b.ID] = Pt{X: along, Y: cur}
			} else {
				pos[b.ID] = Pt{X: cur, Y: along}
			}
			cur += span + nodeGap
		}
		along += depthMax + rankGap
	}
	return pos
}

// barycenter 平均父节点槽位，否则退回插入顺序。
func barycenter(par []string, slot map[string]float64, fallback float64) float64 {
	var sum float64
	count := 0
	for _, p := range par {
		if v, ok := slot[p]; ok {
			sum += v
			count++
		}
	}
	if count == 0 {
		return fallback
	}
	return sum / float64(count)
}

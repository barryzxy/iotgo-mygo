package flow

import "sort"

// LayoutDir picks the axis that graph ranks advance along.
type LayoutDir int

// The two directions AutoLayout can grow a graph.
const (
	// LayoutLR advances ranks left to right; the default.
	LayoutLR LayoutDir = iota
	// LayoutTB advances ranks top to bottom.
	LayoutTB
)

// LayoutBox is the minimal geometry AutoLayout needs to place one node.
type LayoutBox struct {
	// ID keys the node so edges can reference it and callers map back.
	ID string
	// W, H are the box size, used to stack ranks without overlap.
	W, H float64
}

// AutoLayout ranks boxes topologically, then orders each rank by barycenter
// to cut edge crossings, and returns every node's world top-left. Callers
// pass the between-rank and within-rank gaps in world units.
//
// The sweep is Kahn longest-path; nodes caught in a cycle are appended after
// their visited parents so no box is dropped when the graph is not a DAG.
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

	// Longest-path rank by Kahn sweep; queue seeds on zero in-degree.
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
	// Rank leftover cycle members just past their visited parents.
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

	// Barycenter pass orders each rank by the mean slot of its parents.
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

	// Place ranks along the chosen axis, centering each rank crosswise.
	along := 60.0
	for r := 0; r <= maxRank; r++ {
		layer := layers[r]
		if len(layer) == 0 {
			continue
		}
		var crossMax, crossTotal float64
		for i, b := range layer {
			cross, thick := b.W, b.H
			if dir == LayoutTB {
				cross, thick = b.H, b.W
			}
			if thick > crossMax {
				crossMax = thick
			}
			crossTotal += cross
			if i > 0 {
				crossTotal += nodeGap
			}
		}
		cur := -crossTotal * 0.5
		for _, b := range layer {
			cross := b.W
			if dir == LayoutTB {
				cross = b.H
			}
			if dir == LayoutLR {
				pos[b.ID] = Pt{X: along, Y: cur}
			} else {
				pos[b.ID] = Pt{X: cur, Y: along}
			}
			cur += cross + nodeGap
		}
		along += crossMax + rankGap
	}
	return pos
}

// barycenter averages parent slots, falling back to insertion order.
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

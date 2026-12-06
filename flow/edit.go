package flow

import "strconv"

// RemoveNodes drops the named nodes and every edge touching them, then records
// the edit. It reports how many distinct, present nodes actually went away.
func (g *FlowGraph) RemoveNodes(ids []string) int {
	doomed := make(map[string]bool, len(ids))
	present := 0
	for _, id := range ids {
		if !doomed[id] && g.nodeIndex(id) >= 0 {
			doomed[id] = true
			present++
		}
	}
	if present == 0 {
		return 0
	}
	kept := g.Nodes[:0]
	for _, n := range g.Nodes {
		if !doomed[n.ID] {
			kept = append(kept, n)
		}
	}
	g.Nodes = kept
	edges := g.Edges[:0]
	for _, e := range g.Edges {
		if !doomed[e.From] && !doomed[e.To] {
			edges = append(edges, e)
		}
	}
	g.Edges = edges
	g.Commit()
	return present
}

// DuplicateNodes copies the named nodes by dx, dy, giving each a fresh unique
// ID. Edges whose both ends were duplicated come along, rewired to the copies.
// It records one edit and returns the new node IDs in input order.
func (g *FlowGraph) DuplicateNodes(ids []string, dx, dy float64) []string {
	fresh := make(map[string]string, len(ids))
	added := make([]FlowNode, 0, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		i := g.nodeIndex(id)
		if i < 0 || fresh[id] != "" {
			continue
		}
		src := g.Nodes[i]
		nid := g.freeID(id)
		n := src
		n.ID = nid
		n.X += dx
		n.Y += dy
		n.Ports = append([]Socket(nil), src.Ports...)
		n.Fields = append([]NodeField(nil), src.Fields...)
		added = append(added, n)
		fresh[id] = nid
		out = append(out, nid)
	}
	g.Nodes = append(g.Nodes, added...)
	var links []FlowEdge
	for _, e := range g.Edges {
		a, b := fresh[e.From], fresh[e.To]
		if a != "" && b != "" {
			e.From, e.To = a, b
			links = append(links, e)
		}
	}
	g.Edges = append(g.Edges, links...)
	g.Commit()
	return out
}

// freeID returns id with a numeric tail so it clashes with no existing node.
func (g *FlowGraph) freeID(id string) string {
	if g.nodeIndex(id) < 0 {
		return id
	}
	for n := 2; ; n++ {
		cand := id + "-" + strconv.Itoa(n)
		if g.nodeIndex(cand) < 0 {
			return cand
		}
	}
}

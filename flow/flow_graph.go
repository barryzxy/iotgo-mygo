package flow

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// FlowNode is one box placed in world space.
type FlowNode struct {
	// ID is stable and unique; ports link by it.
	ID string
	// Label is the text drawn in the box.
	Label string
	// X, Y are the world top-left; W, H the size.
	X, Y, W, H float64
	// In and Out give the node an input, output port.
	In, Out bool
	// Status is the node's live state; Neutral draws no indicator.
	Status theme.Status
	// Busy marks Status as still running, so its dot gets a ring.
	Busy bool
}

// FlowEdge links one node's output to another's input.
// Label is optional text drawn as a pill at the edge midpoint (DataEdge).
type FlowEdge struct {
	From, To string
	Label    string
}

// flowSnapshot is one undoable copy of the graph.
type flowSnapshot struct {
	nodes []FlowNode
	edges []FlowEdge
}

// FlowGraph is an editable node graph; keep one per editor.
type FlowGraph struct {
	Nodes []FlowNode
	Edges []FlowEdge
	hist  *History[flowSnapshot]
}

// clone copies the graph into an undo snapshot.
func (g *FlowGraph) clone() flowSnapshot {
	return flowSnapshot{
		nodes: append([]FlowNode(nil), g.Nodes...),
		edges: append([]FlowEdge(nil), g.Edges...),
	}
}

// apply restores a snapshot into the live slices.
func (g *FlowGraph) apply(s flowSnapshot) {
	g.Nodes = append([]FlowNode(nil), s.nodes...)
	g.Edges = append([]FlowEdge(nil), s.edges...)
}

// Reset starts a fresh undo stack seeded with the graph.
func (g *FlowGraph) Reset(limit int) {
	g.hist = NewHistory[flowSnapshot](limit)
	g.hist.Push(g.clone())
}

// Commit records the current graph as an undoable state.
func (g *FlowGraph) Commit() {
	if g.hist == nil {
		g.Reset(64)
		return
	}
	if g.hist.Current().equal(g.clone()) {
		return
	}
	g.hist.Push(g.clone())
}

// equal reports whether two snapshots hold the same graph.
func (s flowSnapshot) equal(o flowSnapshot) bool {
	if len(s.nodes) != len(o.nodes) || len(s.edges) != len(o.edges) {
		return false
	}
	for i := range s.nodes {
		if s.nodes[i] != o.nodes[i] {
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

// Undo rolls the graph back one edit and reports success.
func (g *FlowGraph) Undo() bool {
	if g.hist == nil || !g.hist.CanUndo() {
		return false
	}
	g.apply(g.hist.Undo())
	return true
}

// Redo reapplies one rolled-back edit and reports success.
func (g *FlowGraph) Redo() bool {
	if g.hist == nil || !g.hist.CanRedo() {
		return false
	}
	g.apply(g.hist.Redo())
	return true
}

// AutoLayout repositions nodes into topological ranks and records the edit.
//
// It borrows the tier-1 flow ranker so the geometry stays testable without a
// live editor; default sizes stand in for nodes the host never measured.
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

// nodeIndex returns the position of id, or -1.
func (g *FlowGraph) nodeIndex(id string) int {
	for i := range g.Nodes {
		if g.Nodes[i].ID == id {
			return i
		}
	}
	return -1
}

// AddNode appends a box and returns whether it was new.
func (g *FlowGraph) AddNode(n FlowNode) bool {
	if n.ID == "" || g.nodeIndex(n.ID) >= 0 {
		return false
	}
	g.Nodes = append(g.Nodes, n)
	return true
}

// Link adds an unlabelled edge unless it loops or duplicates.
func (g *FlowGraph) Link(from, to string) bool {
	return g.LinkLabel(from, to, "")
}

// LinkLabel adds an edge carrying a midpoint label, same dedup rules as Link.
func (g *FlowGraph) LinkLabel(from, to, label string) bool {
	if from == to || g.nodeIndex(from) < 0 || g.nodeIndex(to) < 0 {
		return false
	}
	for _, e := range g.Edges {
		if e.From == from && e.To == to {
			return false
		}
	}
	g.Edges = append(g.Edges, FlowEdge{From: from, To: to, Label: label})
	return true
}

// portOut returns a node's output port in world space.
func (g *FlowGraph) portOut(i int) Pt {
	n := g.Nodes[i]
	return Pt{X: n.X + n.W, Y: n.Y + n.H/2}
}

// portIn returns a node's input port in world space.
func (g *FlowGraph) portIn(i int) Pt {
	n := g.Nodes[i]
	return Pt{X: n.X, Y: n.Y + n.H/2}
}

// hit returns the node whose box holds p, or -1.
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

// hitPort finds a port near p and its direction.
func (g *FlowGraph) hitPort(p Pt, r float64) (int, bool) {
	for i, n := range g.Nodes {
		if n.Out && dist(p, g.portOut(i)) <= r {
			return i, true
		}
		if n.In && dist(p, g.portIn(i)) <= r {
			return i, false
		}
	}
	return -1, false
}

// dist is the distance between two world points.
func dist(a, b Pt) float64 {
	return math.Hypot(a.X-b.X, a.Y-b.Y)
}

package diagram

import (
	"math"

	fl "github.com/barryzxy/iotgo-mygo/flow"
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
}

// FlowEdge links one node's output to another's input.
type FlowEdge struct{ From, To string }

// flowSnapshot is one undoable copy of the graph.
type flowSnapshot struct {
	nodes []FlowNode
	edges []FlowEdge
}

// FlowGraph is an editable node graph; keep one per editor.
type FlowGraph struct {
	Nodes []FlowNode
	Edges []FlowEdge
	hist  *fl.History[flowSnapshot]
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
	g.hist = fl.NewHistory[flowSnapshot](limit)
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

// Link adds an edge unless it loops or duplicates.
func (g *FlowGraph) Link(from, to string) bool {
	if from == to || g.nodeIndex(from) < 0 || g.nodeIndex(to) < 0 {
		return false
	}
	for _, e := range g.Edges {
		if e.From == from && e.To == to {
			return false
		}
	}
	g.Edges = append(g.Edges, FlowEdge{From: from, To: to})
	return true
}

// portOut returns a node's output port in world space.
func (g *FlowGraph) portOut(i int) fl.Pt {
	n := g.Nodes[i]
	return fl.Pt{X: n.X + n.W, Y: n.Y + n.H/2}
}

// portIn returns a node's input port in world space.
func (g *FlowGraph) portIn(i int) fl.Pt {
	n := g.Nodes[i]
	return fl.Pt{X: n.X, Y: n.Y + n.H/2}
}

// hit returns the node whose box holds p, or -1.
func (g *FlowGraph) hit(p fl.Pt) int {
	for i, n := range g.Nodes {
		lo := fl.Pt{X: n.X, Y: n.Y}
		hi := fl.Pt{X: n.X + n.W, Y: n.Y + n.H}
		if fl.InRect(p, lo, hi) {
			return i
		}
	}
	return -1
}

// hitPort finds a port near p and its direction.
func (g *FlowGraph) hitPort(p fl.Pt, r float64) (int, bool) {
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
func dist(a, b fl.Pt) float64 {
	return math.Hypot(a.X-b.X, a.Y-b.Y)
}

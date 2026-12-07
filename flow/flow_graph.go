package flow

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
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
	// Ports, when set, replaces the In/Out handles with named sockets on
	// chosen sides; empty keeps the legacy left-in, right-out behaviour.
	Ports []Socket
	// Variant sets the node's visual role; Base is the ordinary box.
	Variant NodeVariant
	// Subtitle is a dimmer second line drawn under the label.
	Subtitle string
	// Accent tints the node's fill; its zero value inherits the surface.
	Accent style.Color
	// Fields are optional label/value rows packed under the label.
	Fields []NodeField
}

// PortSide names the node edge a socket sits on. It is the screen's Side:
// a socket and a link's end attach to
// an edge the same way, and both enums
// were written in the same order, so one name serves the pair. The screen
// adds SideCenter, which a socket never uses.
type PortSide = Side

// PortKind is a socket's direction.
type PortKind int

// The two socket directions.
const (
	PortInput PortKind = iota
	PortOutput
)

// Port is one connection socket on a node edge; edges name it by ID.
type Socket struct {
	// ID is unique within the node and referenced by FlowEdge ends.
	ID string
	// Kind marks the socket as an input or an output.
	Kind PortKind
	// Side is the node edge the socket sits on.
	Side PortSide
}

// NodeVariant picks a node's visual role.
type NodeVariant int

// The node roles the editor draws. NodeGroup is a translucent backdrop meant
// to sit behind other nodes; NodeAnnotation is a borderless note with no
// sockets; both skip the ordinary box chrome.
const (
	NodeBase NodeVariant = iota
	NodeGroup
	NodeAnnotation
)

// NodeField is one label/value row drawn inside a node body.
type NodeField struct {
	Label string
	Value string
}

// FlowEdge links one node's output to another's input.
// Label is optional text drawn as a pill at the edge midpoint (DataEdge).
// Color tints the stroke; its zero value inherits the editor's edge ink.
// SourcePort, TargetPort name the sockets linked; empty uses the node's
// default output, input and, for legacy nodes, the In/Out handle.
// Animated sends a travelling packet along the edge, like React Flow.
type FlowEdge struct {
	From, To   string
	Label      string
	Color      style.Color
	SourcePort string
	TargetPort string
	Animated   bool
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

// clone copies the graph into an undo snapshot, deep-copying each node's
// ports so later edits cannot alias a stored state.
func (g *FlowGraph) clone() flowSnapshot {
	return flowSnapshot{
		nodes: copyNodes(g.Nodes),
		edges: append([]FlowEdge(nil), g.Edges...),
	}
}

// apply restores a snapshot into the live slices, again deep-copying ports.
func (g *FlowGraph) apply(s flowSnapshot) {
	g.Nodes = copyNodes(s.nodes)
	g.Edges = append([]FlowEdge(nil), s.edges...)
}

// copyNodes clones a node slice without sharing the port or field arrays.
func copyNodes(src []FlowNode) []FlowNode {
	out := make([]FlowNode, len(src))
	for i, n := range src {
		n.Ports = append([]Socket(nil), n.Ports...)
		n.Fields = append([]NodeField(nil), n.Fields...)
		out[i] = n
	}
	return out
}

// Reset starts a fresh undo stack seeded with the graph.
func (g *FlowGraph) Reset(limit int) {
	g.hist = NewHistory[flowSnapshot](limit)
	g.hist.Push(g.clone())
}

// Commit records the current graph as an undoable state.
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

// equal reports whether two snapshots hold the same graph. FlowNode now
// carries a Ports slice, so == is unavailable and the fields are compared.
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

// equal compares two nodes field by field, then their sockets and rows.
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
	return g.Connect(FlowEdge{From: from, To: to})
}

// LinkLabel adds an edge carrying a midpoint label, same dedup rules as Link.
func (g *FlowGraph) LinkLabel(from, to, label string) bool {
	return g.Connect(FlowEdge{From: from, To: to, Label: label})
}

// LinkPorts adds an edge between two named sockets of the end nodes.
func (g *FlowGraph) LinkPorts(from, fromPort, to, toPort string) bool {
	return g.Connect(FlowEdge{From: from, SourcePort: fromPort, To: to, TargetPort: toPort})
}

// Connect appends an edge unless it loops, dangles, or repeats one with the
// same ends and ports. It is the single authority the other link helpers use.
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

// sidePoint returns a node's world point on the given socket side.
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

// portAt returns a node's socket point on its side in world space.
func (g *FlowGraph) portAt(i int, side PortSide) Pt {
	return sidePoint(g.Nodes[i], side)
}

// findPort locates a socket by ID, else the first of the wanted kind; ok is
// false when the node declares no ports, so callers fall back to In/Out.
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

// edgePorts resolves an edge's two ends, legacy In/Out when a port misses.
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

// hasInput reports whether a node can receive a link: legacy In or any input
// socket.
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

// portID names a grabbed socket, empty for a legacy handle.
func (g *FlowGraph) portID(node, port int) string {
	if node < 0 || node >= len(g.Nodes) ||
		port < 0 || port >= len(g.Nodes[node].Ports) {
		return ""
	}
	return g.Nodes[node].Ports[port].ID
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

// hitPort finds a socket near p, giving its node, the socket index (-1 for a
// legacy In/Out handle), and whether it is an output.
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

// dist is the distance between two world points.
func dist(a, b Pt) float64 {
	return math.Hypot(a.X-b.X, a.Y-b.Y)
}

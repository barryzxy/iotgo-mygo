package flow

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// twoNodes returns a graph with two linked-capable boxes.
func twoNodes() *FlowGraph {
	return &FlowGraph{Nodes: []FlowNode{
		{ID: "a", X: 0, Y: 0, W: 100, H: 40, In: true, Out: true},
		{ID: "b", X: 300, Y: 0, W: 100, H: 40, In: true, Out: true},
	}}
}

// Undo restores a committed node move; Redo replays it.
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

// A status change is a distinct snapshot, so undo restores the prior state.
// This guards flowSnapshot.equal, which compares FlowNode values wholesale.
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

// Commit skips a state identical to the last one.
func TestFlowGraphCommitDedup(t *testing.T) {
	g := twoNodes()
	g.Reset(10)
	g.Commit()
	if g.hist.CanUndo() {
		t.Fatalf("empty commit grew the undo stack")
	}
}

// Link rejects loops, unknown ends and duplicates.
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

// LinkLabel stores a midpoint label and still dedups by endpoints.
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

// hit finds a node only inside its box.
func TestFlowGraphHit(t *testing.T) {
	g := twoNodes()
	if g.hit(Pt{X: 5, Y: 5}) != 0 || g.hit(Pt{X: 250, Y: 5}) != -1 {
		t.Errorf("hit wrong for box and gap")
	}
}

// hitPort reports an output port near its point.
func TestFlowGraphHitPort(t *testing.T) {
	g := twoNodes()
	i, out := g.hitPort(Pt{X: 102, Y: 20}, 12)
	if i != 0 || !out {
		t.Fatalf("hitPort = %d,%v, want 0,true", i, out)
	}
}

package flow

import "testing"

// TestAutoLayoutRanksTopologically checks a chain spreads along the axis.
func TestAutoLayoutRanksTopologically(t *testing.T) {
	boxes := []LayoutBox{{ID: "a", W: 100, H: 40}, {ID: "b", W: 100, H: 40}, {ID: "c", W: 100, H: 40}}
	edges := [][2]string{{"a", "b"}, {"b", "c"}}
	pos := AutoLayout(LayoutLR, boxes, edges, 96, 42)
	if !(pos["a"].X < pos["b"].X && pos["b"].X < pos["c"].X) {
		t.Errorf("chain not left to right: %v", pos)
	}
	if pos["a"].Y != pos["b"].Y || pos["b"].Y != pos["c"].Y {
		t.Errorf("single-lane chain drifted in Y: %v", pos)
	}
}

// TestAutoLayoutPlacesFanoutVertically checks siblings split on the cross axis.
func TestAutoLayoutPlacesFanoutVertically(t *testing.T) {
	boxes := []LayoutBox{{ID: "r", W: 80, H: 40}, {ID: "x", W: 80, H: 40}, {ID: "y", W: 80, H: 40}}
	edges := [][2]string{{"r", "x"}, {"r", "y"}}
	pos := AutoLayout(LayoutLR, boxes, edges, 96, 42)
	if pos["x"].Y == pos["y"].Y {
		t.Errorf("fanout children share a slot: %v", pos)
	}
	if !(pos["r"].X < pos["x"].X && pos["r"].X < pos["y"].X) {
		t.Errorf("root not left of children: %v", pos)
	}
}

// TestAutoLayoutSurvivesCycle checks a loop still places every node.
func TestAutoLayoutSurvivesCycle(t *testing.T) {
	boxes := []LayoutBox{{ID: "a", W: 60, H: 30}, {ID: "b", W: 60, H: 30}}
	edges := [][2]string{{"a", "b"}, {"b", "a"}}
	pos := AutoLayout(LayoutTB, boxes, edges, 84, 56)
	if len(pos) != 2 {
		t.Fatalf("cycle dropped a node: %v", pos)
	}
}

// TestAutoLayoutEmpty checks no boxes yields no positions, not a panic.
func TestAutoLayoutEmpty(t *testing.T) {
	if len(AutoLayout(LayoutLR, nil, nil, 96, 42)) != 0 {
		t.Error("empty graph returned positions")
	}
}

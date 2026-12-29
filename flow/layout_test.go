package flow

import "testing"

// TestAutoLayoutRanksTopologically 验链沿轴向展开。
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

// TestAutoLayoutPlacesFanoutVertically 验兄弟节点在横轴分开。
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

// TestAutoLayoutKeepsBoxesApart 验调用方喂的那两个间距真为框留出了地方：同一个秩沿
// 交叉轴让开各自的尺度，秩与秩沿推进轴让开最宽的那一个。上面几条只断言先后与
// 「不同槽」，抽不出轴取反的错：修之前 LR 拿宽度沿 Y 堆 60x200 的框（只隔开 84，
// 三块叠成一块），TB 拿高度沿 Y 推进秩（只走 100，上下秩互叠）。
func TestAutoLayoutKeepsBoxesApart(t *testing.T) {
	boxes := []LayoutBox{
		{ID: "r", W: 60, H: 200},
		{ID: "x", W: 60, H: 200},
		{ID: "y", W: 60, H: 200},
		{ID: "z", W: 60, H: 200},
	}
	edges := [][2]string{{"r", "x"}, {"r", "y"}, {"y", "z"}}
	for _, tc := range []struct {
		dir  LayoutDir
		what string
	}{{LayoutLR, "left to right"}, {LayoutTB, "top to bottom"}} {
		pos := AutoLayout(tc.dir, boxes, edges, 40, 24)
		for i := range boxes {
			for j := i + 1; j < len(boxes); j++ {
				a, b := boxes[i], boxes[j]
				pa, pb := pos[a.ID], pos[b.ID]
				if pa.X < pb.X+a.W && pb.X < pa.X+a.W && pa.Y < pb.Y+a.H && pb.Y < pa.Y+a.H {
					t.Errorf("%s: %v at %v overlaps %v at %v", tc.what, a.ID, pa, b.ID, pb)
				}
			}
		}
	}
}

// TestAutoLayoutSurvivesCycle 验成环时仍放置每个节点。
func TestAutoLayoutSurvivesCycle(t *testing.T) {
	boxes := []LayoutBox{{ID: "a", W: 60, H: 30}, {ID: "b", W: 60, H: 30}}
	edges := [][2]string{{"a", "b"}, {"b", "a"}}
	pos := AutoLayout(LayoutTB, boxes, edges, 84, 56)
	if len(pos) != 2 {
		t.Fatalf("cycle dropped a node: %v", pos)
	}
}

// TestAutoLayoutEmpty 验无框时无位置且不 panic。
func TestAutoLayoutEmpty(t *testing.T) {
	if len(AutoLayout(LayoutLR, nil, nil, 96, 42)) != 0 {
		t.Error("empty graph returned positions")
	}
}

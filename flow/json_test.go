package flow

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
)

// TestSaveLoadJSONRoundTrip 验存回来的图与存出去的一致：富字段（端口、数据行、
// 强调色、状态、变体）都过一遍，不丢不串。颜色用字面量构造，好让往返两侧可比。
func TestSaveLoadJSONRoundTrip(t *testing.T) {
	g := &FlowGraph{}
	// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
	g.AddNode(FlowNode{
		ID: "a", Label: "Alpha", X: 10, Y: 20, W: 120, H: 60,
		In: true, Out: true, Status: theme.StatusSuccess, Busy: true,
		Variant: NodeGroup, Subtitle: "sub", Accent: s.Color{R: 13, G: 148, B: 136, A: 255},
		Ports:  []Socket{{ID: "in", Kind: PortInput, Side: SideTop}, {ID: "out", Kind: PortOutput, Side: SideBottom}},
		Fields: []NodeField{{Label: "rows", Value: "12"}},
	})
	g.AddNode(FlowNode{ID: "b", Label: "Beta"})
	// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
	g.Connect(FlowEdge{
		From: "a", To: "b", Label: "json", SourcePort: "out", TargetPort: "in",
		Animated: true, Color: s.Color{R: 234, G: 88, B: 12, A: 255},
	})

	data, err := g.SaveJSON()
	if err != nil {
		t.Fatalf("SaveJSON 失败：%v", err)
	}
	got, err := LoadJSON(data)
	if err != nil {
		t.Fatalf("LoadJSON 失败：%v", err)
	}
	if len(got.Nodes) != 2 || len(got.Edges) != 1 {
		t.Fatalf("回读得 %d 节点 %d 边，想要 2 1", len(got.Nodes), len(got.Edges))
	}
	if !got.Nodes[0].equal(g.Nodes[0]) {
		t.Errorf("节点 a 往返不一致：%+v", got.Nodes[0])
	}
	if got.Edges[0] != g.Edges[0] {
		t.Errorf("边往返不一致：%+v", got.Edges[0])
	}
}

// TestLoadJSONDropsDanglingEdges 验端点找不到节点时边被丢掉，画布不会因悬空引用
// 按下标取节点而 panic。
func TestLoadJSONDropsDanglingEdges(t *testing.T) {
	doc := `{"version":1,"nodes":[{"id":"a"}],"edges":[{"from":"a","to":"ghost"}]}`
	g, err := LoadJSON([]byte(doc))
	if err != nil {
		t.Fatalf("LoadJSON 失败：%v", err)
	}
	if len(g.Edges) != 0 {
		t.Fatalf("悬空边没被丢掉：%+v", g.Edges)
	}
}

// TestLoadJSONRejectsGarbage 验坏数据返回错误而不是半张图。
func TestLoadJSONRejectsGarbage(t *testing.T) {
	if _, err := LoadJSON([]byte("{not json")); err == nil {
		t.Fatal("坏 JSON 没报错")
	}
}

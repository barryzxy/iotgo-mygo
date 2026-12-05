package flow

import "testing"

// TestDefaultPaletteKindsUnique 验默认调色板每个模板都有非空且不重的 Kind，
// 否则 SpawnFromTemplate 的前缀会撞。
func TestDefaultPaletteKindsUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, tpl := range DefaultPalette() {
		if tpl.Kind == "" || seen[tpl.Kind] {
			t.Fatalf("Kind 空或重复：%q", tpl.Kind)
		}
		seen[tpl.Kind] = true
	}
	if len(seen) == 0 {
		t.Fatal("默认调色板是空的")
	}
}

// TestSpawnFromTemplateAddsNode 验点模板真往图里加了带前缀 ID 的节点，空 Kind
// 的模板被拒。
func TestSpawnFromTemplateAddsNode(t *testing.T) {
	g := &FlowGraph{}
	id := g.SpawnFromTemplate(NodeTemplate{Kind: "transform", Title: "Transform"})
	if id == "" || g.nodeIndex(id) < 0 {
		t.Fatalf("没生成可用节点，id=%q", id)
	}
	if g.nodeIndex("transform") < 0 {
		t.Errorf("ID 没带上 Kind 前缀：%q", id)
	}
	if g.SpawnFromTemplate(NodeTemplate{}) != "" {
		t.Error("空 Kind 竟被生成")
	}
}

// TestPresetsResolve 验预设图节点齐全、每条边两端都解析得到、拓扑序覆盖全部节点。
func TestPresetsResolve(t *testing.T) {
	for name, g := range map[string]*FlowGraph{"schema": PresetDatabaseSchema(), "etl": PresetDataPipeline()} {
		if len(g.Nodes) != 4 || len(g.Edges) == 0 {
			t.Fatalf("%s：节点/边不对 %d %d", name, len(g.Nodes), len(g.Edges))
		}
		for _, e := range g.Edges {
			if g.nodeIndex(e.From) < 0 || g.nodeIndex(e.To) < 0 {
				t.Fatalf("%s：边 %+v 悬空", name, e)
			}
		}
		if len(g.TopologicalOrder()) != len(g.Nodes) {
			t.Errorf("%s：拓扑序没覆盖全部节点", name)
		}
	}
}

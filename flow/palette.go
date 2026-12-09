package flow

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
)

// NodeTemplate 是面板项：点一下生成同形节点。Kind 作为生成 ID 前缀；空 Kind 不可用。
type NodeTemplate struct {
	// Kind 是生成节点 ID 前缀背后的稳定 id。
	Kind string
	// Title 是框标签与面板行文本。
	Title string
	// Subtitle 是较暗的第二行。
	Subtitle string
	// Badge 是行右缘短标签。
	Badge string
	// Accent 同时为面板条与节点填充上色。
	Accent s.Color
	// Status 为节点实时指示器设初值。
	Status theme.Status
	// Variant 设置节点的视觉角色。
	Variant NodeVariant
	// In、Out 在 Ports 为空时为生成节点提供旧式把手。
	In, Out bool
	// Ports 若设置，则以命名 socket 取代把手。
	Ports []Socket
	// Fields 是标签下打包的起始标签/值行。
	Fields []NodeField
}

// NodeTemplates 返回节点编辑器可提供的现成模板。
func NodeTemplates() []NodeTemplate {
	return []NodeTemplate{
		{Kind: "source", Title: "Data Source", Subtitle: "where rows come from", Badge: "io",
			Accent: s.RGB(13, 148, 136), Status: theme.StatusSuccess, In: false, Out: true},
		{Kind: "transform", Title: "Transform", Subtitle: "map, filter, join", Badge: "step",
			Accent: s.RGB(59, 130, 246), Status: theme.StatusInfo,
			Ports: []Socket{{ID: "in", Kind: PortInput, Side: SideLeft}, {ID: "out", Kind: PortOutput, Side: SideRight}}},
		{Kind: "store", Title: "Store", Subtitle: "table or bucket", Badge: "db",
			Accent: s.RGB(99, 102, 241), Status: theme.StatusNeutral,
			Ports: []Socket{{ID: "in", Kind: PortInput, Side: SideLeft}, {ID: "out", Kind: PortOutput, Side: SideRight}}},
		{Kind: "view", Title: "View", Subtitle: "what a human reads", Badge: "ui",
			Accent: s.RGB(217, 119, 6), Status: theme.StatusWarning, In: true, Out: false},
		{Kind: "note", Title: "Annotation", Subtitle: "borderless remark", Badge: "note",
			Variant: NodeAnnotation},
	}
}

// SpawnFromTemplate 按模板 t 添加节点，位置随节点数级联偏移。记录一次编辑并返回新 ID；
// t 无 Kind 时返回空串。
func (g *FlowGraph) SpawnFromTemplate(t NodeTemplate) string {
	if t.Kind == "" {
		return ""
	}
	step := float64(len(g.Nodes) % 8)
	n := FlowNode{
		ID: g.freeID(t.Kind), Label: t.Title, Subtitle: t.Subtitle,
		W: edNodeW, H: edNodeH,
		X: 40 + step*edNodeW*0.6, Y: 40 + step*edNodeH*1.4,
		In: t.In, Out: t.Out, Status: t.Status, Variant: t.Variant, Accent: t.Accent,
		Ports:  append([]Socket(nil), t.Ports...),
		Fields: append([]NodeField(nil), t.Fields...),
	}
	if !g.AddNode(n) {
		return ""
	}
	g.Commit()
	return n.ID
}

// box 是 schema 式节点：固定尺寸供 AutoLayout 定秩。
func box(id, label, subtitle string, accent s.Color, st theme.Status, cols ...string) FlowNode {
	n := FlowNode{
		ID: id, Label: label, Subtitle: subtitle,
		W: edNodeW, H: edNodeH, In: true, Out: true, Status: st, Accent: accent,
	}
	for _, c := range cols {
		n.Fields = append(n.Fields, NodeField{Label: c, Value: "·"})
	}
	return n
}

// PresetDatabaseSchema 返回外键图：两张事实表及其指向的维表，自左向右布局。
func PresetDatabaseSchema() *FlowGraph {
	g := &FlowGraph{}
	g.AddNode(box("users", "users", "dimension", s.RGB(13, 148, 136), theme.StatusNeutral, "id", "name", "email"))
	g.AddNode(box("products", "products", "dimension", s.RGB(13, 148, 136), theme.StatusNeutral, "id", "price"))
	g.AddNode(box("orders", "orders", "fact", s.RGB(99, 102, 241), theme.StatusInfo, "id", "user_id", "total"))
	g.AddNode(box("items", "order_items", "fact", s.RGB(99, 102, 241), theme.StatusInfo, "order_id", "product_id"))
	g.LinkLabel("users", "orders", "user_id")
	g.LinkLabel("orders", "items", "order_id")
	g.LinkLabel("products", "items", "product_id")
	g.AutoLayout(LayoutLR)
	g.Reset(64)
	return g
}

// PresetDataPipeline 返回带动画数据包的 ETL 线，可直接用于运行模拟。
func PresetDataPipeline() *FlowGraph {
	g := &FlowGraph{}
	g.AddNode(box("extract", "Extract", "pull rows", s.RGB(13, 148, 136), theme.StatusSuccess))
	g.AddNode(box("clean", "Clean", "drop nulls", s.RGB(59, 130, 246), theme.StatusInfo))
	g.AddNode(box("load", "Load", "warehouse", s.RGB(99, 102, 241), theme.StatusNeutral))
	g.AddNode(box("report", "Report", "daily rollup", s.RGB(217, 119, 6), theme.StatusWarning))
	g.Connect(FlowEdge{From: "extract", To: "clean", Animated: true})
	g.Connect(FlowEdge{From: "clean", To: "load", Animated: true})
	g.Connect(FlowEdge{From: "load", To: "report", Animated: true})
	g.AutoLayout(LayoutLR)
	g.Reset(64)
	return g
}

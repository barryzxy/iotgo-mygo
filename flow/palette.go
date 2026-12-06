package flow

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// NodeTemplate is a palette entry: one click spawns a node shaped like it.
// Kind prefixes the generated ID; empty Kind means the template is unusable.
type NodeTemplate struct {
	// Kind is the stable id behind the spawned node's prefix.
	Kind string
	// Title is the box label and palette row text.
	Title string
	// Subtitle is the dimmer second line.
	Subtitle string
	// Badge is a short tag drawn at the row's right edge.
	Badge string
	// Accent tints both the palette bar and the node fill.
	Accent ui.Color
	// Status seeds the node's live indicator.
	Status theme.Status
	// Variant sets the node's visual role.
	Variant NodeVariant
	// In and Out give the spawned node legacy handles when Ports is empty.
	In, Out bool
	// Ports, when set, replaces the handles with named sockets.
	Ports []Socket
	// Fields are starter label/value rows packed under the label.
	Fields []NodeField
}

// NodeTemplates returns the ready-made templates a node editor can offer.
func NodeTemplates() []NodeTemplate {
	return []NodeTemplate{
		{Kind: "source", Title: "Data Source", Subtitle: "where rows come from", Badge: "io",
			Accent: ui.RGB(13, 148, 136), Status: theme.StatusSuccess, In: false, Out: true},
		{Kind: "transform", Title: "Transform", Subtitle: "map, filter, join", Badge: "step",
			Accent: ui.RGB(59, 130, 246), Status: theme.StatusInfo,
			Ports: []Socket{{ID: "in", Kind: PortInput, Side: SideLeft}, {ID: "out", Kind: PortOutput, Side: SideRight}}},
		{Kind: "store", Title: "Store", Subtitle: "table or bucket", Badge: "db",
			Accent: ui.RGB(99, 102, 241), Status: theme.StatusNeutral,
			Ports: []Socket{{ID: "in", Kind: PortInput, Side: SideLeft}, {ID: "out", Kind: PortOutput, Side: SideRight}}},
		{Kind: "view", Title: "View", Subtitle: "what a human reads", Badge: "ui",
			Accent: ui.RGB(217, 119, 6), Status: theme.StatusWarning, In: true, Out: false},
		{Kind: "note", Title: "Annotation", Subtitle: "borderless remark", Badge: "note",
			Variant: NodeAnnotation},
	}
}

// SpawnFromTemplate adds a node shaped like t, cascading its position off
// the node count. It records one edit and returns the new node's ID, or
// an empty string when t carries no Kind.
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

// box is a schema-style node: fixed size so AutoLayout can rank it.
func box(id, label, subtitle string, accent ui.Color, st theme.Status, cols ...string) FlowNode {
	n := FlowNode{
		ID: id, Label: label, Subtitle: subtitle,
		W: edNodeW, H: edNodeH, In: true, Out: true, Status: st, Accent: accent,
	}
	for _, c := range cols {
		n.Fields = append(n.Fields, NodeField{Label: c, Value: "·"})
	}
	return n
}

// PresetDatabaseSchema returns a foreign-key graph: two fact tables and the
// dimension tables they point at, laid out left to right.
func PresetDatabaseSchema() *FlowGraph {
	g := &FlowGraph{}
	g.AddNode(box("users", "users", "dimension", ui.RGB(13, 148, 136), theme.StatusNeutral, "id", "name", "email"))
	g.AddNode(box("products", "products", "dimension", ui.RGB(13, 148, 136), theme.StatusNeutral, "id", "price"))
	g.AddNode(box("orders", "orders", "fact", ui.RGB(99, 102, 241), theme.StatusInfo, "id", "user_id", "total"))
	g.AddNode(box("items", "order_items", "fact", ui.RGB(99, 102, 241), theme.StatusInfo, "order_id", "product_id"))
	g.LinkLabel("users", "orders", "user_id")
	g.LinkLabel("orders", "items", "order_id")
	g.LinkLabel("products", "items", "product_id")
	g.AutoLayout(LayoutLR)
	g.Reset(64)
	return g
}

// PresetDataPipeline returns an extract-transform-load line whose edges carry
// an animated packet, ready for a run simulation.
func PresetDataPipeline() *FlowGraph {
	g := &FlowGraph{}
	g.AddNode(box("extract", "Extract", "pull rows", ui.RGB(13, 148, 136), theme.StatusSuccess))
	g.AddNode(box("clean", "Clean", "drop nulls", ui.RGB(59, 130, 246), theme.StatusInfo))
	g.AddNode(box("load", "Load", "warehouse", ui.RGB(99, 102, 241), theme.StatusNeutral))
	g.AddNode(box("report", "Report", "daily rollup", ui.RGB(217, 119, 6), theme.StatusWarning))
	g.Connect(FlowEdge{From: "extract", To: "clean", Animated: true})
	g.Connect(FlowEdge{From: "clean", To: "load", Animated: true})
	g.Connect(FlowEdge{From: "load", To: "report", Animated: true})
	g.AutoLayout(LayoutLR)
	g.Reset(64)
	return g
}

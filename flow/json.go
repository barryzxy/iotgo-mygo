package flow

import (
	"encoding/json"

	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
)

// colorJSON 用四字节携带 ui.Color，以便在线路中存活，
// 而不依赖包内私有的广色域字段。
type colorJSON struct {
	RGBA [4]uint8 `json:"rgba"`
}

// toColor 快照颜色的 sRGB 通道。
func toColor(c s.Color) colorJSON {
	return colorJSON{RGBA: [4]uint8{c.R, c.G, c.B, c.A}}
}

// color 从存储的通道重建普通 sRGB 颜色。通道经构造函数而非字面量，
// 因为字面量会使颜色标记为未设置，未设置的颜色在 style 读取时会被丢弃。
func (c colorJSON) color() s.Color {
	return s.RGBA(c.RGBA[0], c.RGBA[1], c.RGBA[2], float32(c.RGBA[3])/255)
}

// portJSON 镜像 Port；Kind 与 Side 以整数值传输。
type portJSON struct {
	ID   string `json:"id"`
	Kind int    `json:"kind"`
	Side int    `json:"side"`
}

// fieldJSON 镜像 NodeField。
type fieldJSON struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// nodeJSON 镜像 FlowNode，仅省略撤销历史。
type nodeJSON struct {
	ID       string      `json:"id"`
	Label    string      `json:"label,omitempty"`
	Subtitle string      `json:"subtitle,omitempty"`
	X        float64     `json:"x"`
	Y        float64     `json:"y"`
	W        float64     `json:"w"`
	H        float64     `json:"h"`
	In       bool        `json:"in,omitempty"`
	Out      bool        `json:"out,omitempty"`
	Status   int         `json:"status,omitempty"`
	Busy     bool        `json:"busy,omitempty"`
	Variant  int         `json:"variant,omitempty"`
	Accent   colorJSON   `json:"accent"`
	Ports    []portJSON  `json:"ports,omitempty"`
	Fields   []fieldJSON `json:"fields,omitempty"`
}

// edgeJSON 镜像 FlowEdge。
type edgeJSON struct {
	From       string    `json:"from"`
	To         string    `json:"to"`
	Label      string    `json:"label,omitempty"`
	SourcePort string    `json:"sourcePort,omitempty"`
	TargetPort string    `json:"targetPort,omitempty"`
	Animated   bool      `json:"animated,omitempty"`
	Color      colorJSON `json:"color"`
}

// graphJSON 是文件信封；Version 门控未来迁移。
type graphJSON struct {
	Version int        `json:"version"`
	Nodes   []nodeJSON `json:"nodes"`
	Edges   []edgeJSON `json:"edges"`
}

// SaveJSON 编码图的节点与边。撤销历史不属于文档，故故意省略。
func (g *FlowGraph) SaveJSON() ([]byte, error) {
	out := graphJSON{Version: 1, Nodes: make([]nodeJSON, len(g.Nodes)), Edges: make([]edgeJSON, len(g.Edges))}
	for i, n := range g.Nodes {
		out.Nodes[i] = nodeToJSON(n)
	}
	for i, e := range g.Edges {
		out.Edges[i] = edgeToJSON(e)
	}
	return json.MarshalIndent(out, "", "  ")
}

// LoadJSON 将 SaveJSON 保存的文档解码到新的可编辑图。
// 引用缺失节点的边会被丢弃，以免画布解析端点时碰到不存在的框。
func LoadJSON(data []byte) (*FlowGraph, error) {
	var in graphJSON
	if err := json.Unmarshal(data, &in); err != nil {
		return nil, err
	}
	g := &FlowGraph{Nodes: make([]FlowNode, len(in.Nodes)), Edges: make([]FlowEdge, 0, len(in.Edges))}
	for i, n := range in.Nodes {
		g.Nodes[i] = n.node()
	}
	for _, e := range in.Edges {
		if g.nodeIndex(e.From) < 0 || g.nodeIndex(e.To) < 0 {
			continue
		}
		g.Edges = append(g.Edges, e.edge())
	}
	g.Reset(64)
	return g, nil
}

// nodeToJSON 将活动节点投影到线路形式。
func nodeToJSON(n FlowNode) nodeJSON {
	out := nodeJSON{
		ID: n.ID, Label: n.Label, Subtitle: n.Subtitle,
		X: n.X, Y: n.Y, W: n.W, H: n.H,
		In: n.In, Out: n.Out, Status: int(n.Status), Busy: n.Busy,
		Variant: int(n.Variant), Accent: toColor(n.Accent),
	}
	for _, p := range n.Ports {
		out.Ports = append(out.Ports, portJSON{ID: p.ID, Kind: int(p.Kind), Side: int(p.Side)})
	}
	for _, f := range n.Fields {
		out.Fields = append(out.Fields, fieldJSON{Label: f.Label, Value: f.Value})
	}
	return out
}

// node 从线路形式重建 FlowNode。
func (n nodeJSON) node() FlowNode {
	out := FlowNode{
		ID: n.ID, Label: n.Label, Subtitle: n.Subtitle,
		X: n.X, Y: n.Y, W: n.W, H: n.H,
		In: n.In, Out: n.Out, Status: theme.Status(n.Status), Busy: n.Busy,
		Variant: NodeVariant(n.Variant), Accent: n.Accent.color(),
	}
	for _, p := range n.Ports {
		out.Ports = append(out.Ports, Socket{ID: p.ID, Kind: PortKind(p.Kind), Side: PortSide(p.Side)})
	}
	for _, f := range n.Fields {
		out.Fields = append(out.Fields, NodeField{Label: f.Label, Value: f.Value})
	}
	return out
}

// edgeToJSON 将活动边投影到线路形式。
func edgeToJSON(e FlowEdge) edgeJSON {
	return edgeJSON{
		From: e.From, To: e.To, Label: e.Label,
		SourcePort: e.SourcePort, TargetPort: e.TargetPort,
		Animated: e.Animated, Color: toColor(e.Color),
	}
}

// edge 从线路形式重建 FlowEdge。
func (e edgeJSON) edge() FlowEdge {
	return FlowEdge{
		From: e.From, To: e.To, Label: e.Label,
		SourcePort: e.SourcePort, TargetPort: e.TargetPort,
		Animated: e.Animated, Color: e.Color.color(),
	}
}

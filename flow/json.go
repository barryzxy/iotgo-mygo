package flow

import (
	"encoding/json"

	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
)

// colorJSON carries a ui.Color as four bytes so it survives the wire without
// the package-private wide-gamut field.
type colorJSON struct {
	RGBA [4]uint8 `json:"rgba"`
}

// toColor snapshots the color's sRGB channels.
func toColor(c s.Color) colorJSON {
	return colorJSON{RGBA: [4]uint8{c.R, c.G, c.B, c.A}}
}

// color rebuilds a plain sRGB color from the stored channels. The channels go
// through a constructor rather than a literal, because a literal leaves the
// color flagged unset and an unset color is dropped where a style reads it.
func (c colorJSON) color() s.Color {
	return s.RGBA(c.RGBA[0], c.RGBA[1], c.RGBA[2], float32(c.RGBA[3])/255)
}

// portJSON mirrors Port; Kind and Side travel as their integer values.
type portJSON struct {
	ID   string `json:"id"`
	Kind int    `json:"kind"`
	Side int    `json:"side"`
}

// fieldJSON mirrors NodeField.
type fieldJSON struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// nodeJSON mirrors FlowNode, dropping nothing but the undo history.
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

// edgeJSON mirrors FlowEdge.
type edgeJSON struct {
	From       string    `json:"from"`
	To         string    `json:"to"`
	Label      string    `json:"label,omitempty"`
	SourcePort string    `json:"sourcePort,omitempty"`
	TargetPort string    `json:"targetPort,omitempty"`
	Animated   bool      `json:"animated,omitempty"`
	Color      colorJSON `json:"color"`
}

// graphJSON is the file envelope; Version gates future migrations.
type graphJSON struct {
	Version int        `json:"version"`
	Nodes   []nodeJSON `json:"nodes"`
	Edges   []edgeJSON `json:"edges"`
}

// SaveJSON encodes the graph's nodes and edges. The undo history is not part
// of the document, so it is left out on purpose.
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

// LoadJSON decodes a document saved by SaveJSON into a fresh editable graph.
// Edges naming a missing node are dropped so the canvas cannot hit an absent
// box when it resolves their ends.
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

// nodeToJSON projects a live node onto its wire form.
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

// node rebuilds a FlowNode from its wire form.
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

// edgeToJSON projects a live edge onto its wire form.
func edgeToJSON(e FlowEdge) edgeJSON {
	return edgeJSON{
		From: e.From, To: e.To, Label: e.Label,
		SourcePort: e.SourcePort, TargetPort: e.TargetPort,
		Animated: e.Animated, Color: toColor(e.Color),
	}
}

// edge rebuilds a FlowEdge from its wire form.
func (e edgeJSON) edge() FlowEdge {
	return FlowEdge{
		From: e.From, To: e.To, Label: e.Label,
		SourcePort: e.SourcePort, TargetPort: e.TargetPort,
		Animated: e.Animated, Color: e.Color.color(),
	}
}

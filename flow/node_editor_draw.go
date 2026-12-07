package flow

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// view projects world space onto a drawing rect.
type view struct {
	cam  Camera
	r    ui.Rect
	t    ui.Theme
	col  theme.Colors
	kind EdgeKind
	grid GridKind
}

// screen maps a world point to drawing coordinates.
func (v view) screen(p Pt) (float32, float32) {
	s := v.cam.ToScreen(p)
	return float32(float64(v.r.X) + s.X), float32(float64(v.r.Y) + s.Y)
}

// size scales a world length to drawing units.
func (v view) size(x float64) float32 { return float32(x * v.cam.Zoom) }

// putText paints one line whose top-left is at (x, y), set at size: 1.0 lays
// text out before it is painted, and the editor's drawing has no width to
// wrap at.
func putText(p *ui.Painter, x, y float32, s string, size float32, c style.Color) {
	p.Text(p.ShapeText(s, style.Of(style.FontSize(size)), 0), x, y, c)
}

// paint draws the backdrop, edges, then nodes, then the minimap overlay.
func paint(p *ui.Painter, v view, g *FlowGraph, st *editState) {
	v.paintGrid(p)
	now := p.Now()
	animated := false
	for i, e := range g.Edges {
		a, b := g.nodeIndex(e.From), g.nodeIndex(e.To)
		if a < 0 || b < 0 {
			continue
		}
		ink := v.edgeInk(e, st.isSelected(e.From) || st.isSelected(e.To))
		v.edge(p, g, e, a, b, ink, 1.5)
		if e.Label != "" && v.cam.Zoom >= 0.5 {
			v.edgeLabel(p, g, e, a, b, ink)
		}
		if e.Animated && v.cam.Zoom >= edPacketZoom {
			v.packet(p, v.edgePath(g, e, a, b), ink, packetPhase(now, i))
			animated = true
		}
	}
	if animated {
		p.RepaintAfter(edPacketTick)
	}
	if st.link >= 0 {
		v.temp(p, g, st)
	}
	for _, n := range g.Nodes {
		if n.Variant == NodeGroup {
			v.node(p, n, st.isSelected(n.ID))
		}
	}
	for _, n := range g.Nodes {
		if n.Variant != NodeGroup {
			v.node(p, n, st.isSelected(n.ID))
		}
	}
	v.minimap(p, g, st)
}

// edgeInk picks an edge's stroke: its own color wins, else the selection
// accent, else the neutral border. The zero color means "inherit".
func (v view) edgeInk(e FlowEdge, selected bool) style.Color {
	if e.Color.A != 0 {
		return e.Color
	}
	if selected {
		return v.t.Accent
	}
	return v.t.Border
}

// edge strokes the routed polyline between two nodes.
func (v view) edge(p *ui.Painter, g *FlowGraph, e FlowEdge, a, b int, ink style.Color, w float32) {
	from, to := g.edgePorts(a, b, e.SourcePort, e.TargetPort)
	p.StrokePolyline(v.path(from, to), w, ink)
}

// edgeLabel draws a pill of text at the polyline midpoint, like a DataEdge.
//
// It anchors on the routed path so the pill tracks bends rather than floating
// off a curved edge; the caller skips it once zoom is too small to read.
func (v view) edgeLabel(p *ui.Painter, g *FlowGraph, e FlowEdge, a, b int, ink style.Color) {
	from, to := g.edgePorts(a, b, e.SourcePort, e.TargetPort)
	pts := v.path(from, to)
	m := pts[len(pts)/2]
	fs := v.size(11)
	if fs < 6 {
		return
	}
	pillW := float32(len(e.Label))*fs*0.62 + v.size(10)
	pillH := fs + v.size(6)
	box := ui.Rect{X: m[0] - pillW/2, Y: m[1] - pillH/2, W: pillW, H: pillH}
	p.Fill(box, v.t.Surface, v.t.Radius*0.5)
	p.Border(box, v.t.Border, 1, v.t.Radius*0.5)
	putText(p, m[0], m[1]+fs/2, e.Label, fs, ink)
}

// temp draws the link from port to pointer.
func (v view) temp(p *ui.Painter, g *FlowGraph, st *editState) {
	from, ok := g.findPort(st.link, g.portID(st.link, st.linkPort), PortOutput)
	if !ok {
		from = g.portOut(st.link)
	}
	p.StrokePolyline(v.path(from, st.last), 1.5, v.t.Accent)
}

// path routes a world polyline into drawing coordinates.
func (v view) path(from, to Pt) [][2]float32 {
	poly := Route(v.kind, from, to, edEdgeStep)
	pts := make([][2]float32, len(poly))
	for i, q := range poly {
		pts[i][0], pts[i][1] = v.screen(q)
	}
	return pts
}

// node draws one box, its text, and its ports, branching on the variant.
func (v view) node(p *ui.Painter, n FlowNode, sel bool) {
	if n.W == 0 {
		n.W = edNodeW
	}
	if n.H == 0 {
		n.H = edNodeH
	}
	x, y := v.screen(Pt{X: n.X, Y: n.Y})
	box := ui.Rect{X: x, Y: y, W: v.size(n.W), H: v.size(n.H)}
	switch n.Variant {
	case NodeGroup:
		v.group(p, box, n, sel)
		return
	case NodeAnnotation:
		v.annotation(p, box, n, sel)
		return
	}
	fill, text := v.t.Surface, v.t.Text
	if n.Accent.A != 0 {
		fill = n.Accent
	}
	if sel {
		fill, text = v.t.Accent, v.t.AccentText
	}
	p.Fill(box, fill, v.t.Radius)
	line := v.t.Border
	if n.Status != theme.StatusNeutral && !sel {
		line, _ = v.col.Solid(n.Status)
	}
	p.Border(box, line, 1.5, v.t.Radius)
	if n.Status != theme.StatusNeutral {
		v.status(p, n, box)
	}
	v.nodeText(p, box, n, text)
	if len(n.Ports) == 0 {
		if n.In {
			v.port(p, Pt{X: n.X, Y: n.Y + n.H/2}, v.t.TextMuted)
		}
		if n.Out {
			v.port(p, Pt{X: n.X + n.W, Y: n.Y + n.H/2}, v.t.Accent)
		}
		return
	}
	for _, pt := range n.Ports {
		ing := v.t.TextMuted
		if pt.Kind == PortOutput {
			ing = v.t.Accent
		}
		v.port(p, sidePoint(n, pt.Side), ing)
	}
}

// nodeText draws the label, an optional subtitle, and any field rows. A bare
// node keeps the label centred; a dense one stacks lines from the top.
func (v view) nodeText(p *ui.Painter, box ui.Rect, n FlowNode, text style.Color) {
	fs := v.size(13)
	if fs < 6 {
		return
	}
	label := n.Label
	if label == "" {
		label = n.ID
	}
	dense := n.Subtitle != "" || len(n.Fields) > 0
	base := box.Y + box.H/2 + fs/2
	if dense {
		base = box.Y + v.size(18) + fs/2
	}
	putText(p, box.X+v.size(8), base, label, fs, text)
	if !dense {
		return
	}
	line := v.size(10)
	if line < 5 {
		return
	}
	y := base + fs
	if n.Subtitle != "" {
		putText(p, box.X+v.size(8), y, n.Subtitle, line, v.t.TextMuted)
		y += line * 1.5
	}
	for _, f := range n.Fields {
		if y > box.Y+box.H {
			break
		}
		putText(p, box.X+v.size(8), y, f.Label+": "+f.Value, line, v.t.TextMuted)
		y += line * 1.5
	}
}

// group draws a translucent backdrop that sits behind the base nodes.
func (v view) group(p *ui.Painter, box ui.Rect, n FlowNode, sel bool) {
	fill := v.t.Surface.Alpha(0.4)
	if n.Accent.A != 0 {
		fill = n.Accent.Alpha(0.22)
	}
	if sel {
		fill = v.t.Accent.Alpha(0.22)
	}
	p.Fill(box, fill, v.t.Radius)
	line := v.t.Border
	if sel {
		line = v.t.Accent
	}
	p.Border(box, line, 1, v.t.Radius)
	name := n.Label
	if name == "" {
		name = n.ID
	}
	if fs := v.size(12); fs >= 6 {
		putText(p, box.X+v.size(8), box.Y+fs, name, fs, v.t.TextMuted)
	}
}

// annotation draws a borderless note with no sockets.
func (v view) annotation(p *ui.Painter, box ui.Rect, n FlowNode, sel bool) {
	ink := v.t.TextMuted
	if sel {
		ink = v.t.Accent
	}
	text := n.Label
	if text == "" {
		text = n.ID
	}
	if fs := v.size(12); fs >= 6 {
		putText(p, box.X+v.size(8), box.Y+box.H/2+fs/2, text, fs, ink)
	}
}

// port draws a small connection dot at a world point.
func (v view) port(p *ui.Painter, w Pt, ink style.Color) {
	x, y := v.screen(w)
	r := v.size(edPortR)
	p.Fill(ui.Rect{X: x - r, Y: y - r, W: 2 * r, H: 2 * r}, ink, r)
}

// status paints a corner dot in the node's state color; Busy rings it.
func (v view) status(p *ui.Painter, n FlowNode, box ui.Rect) {
	bg, _ := v.col.Solid(n.Status)
	r := v.size(edPortR)
	cx, cy := box.X+box.W-v.size(10), box.Y+v.size(10)
	if n.Busy {
		rr := r + v.size(2)
		p.Border(ui.Rect{X: cx - rr, Y: cy - rr, W: 2 * rr, H: 2 * rr}, bg.Alpha(0.5), 1.5, rr)
	}
	p.Fill(ui.Rect{X: cx - r, Y: cy - r, W: 2 * r, H: 2 * r}, bg, r)
}

// minimap draws a corner overview and the viewport box.
func (v view) minimap(p *ui.Painter, g *FlowGraph, st *editState) {
	if len(g.Nodes) == 0 {
		return
	}
	lo, hi := bbox(g)
	mx, my := v.r.X+v.r.W-edMapW-8, v.r.Y+8
	p.Fill(ui.Rect{X: mx, Y: my, W: edMapW, H: edMapH}, v.t.Background, v.t.Radius)
	p.Border(ui.Rect{X: mx, Y: my, W: edMapW, H: edMapH}, v.t.Border, 1, v.t.Radius)
	s := scale(lo, hi)
	for _, n := range g.Nodes {
		px := mx + 4 + float32((n.X-lo.X)*s)
		py := my + 4 + float32((n.Y-lo.Y)*s)
		p.Fill(ui.Rect{X: px, Y: py, W: float32(n.W * s), H: float32(n.H * s)}, v.t.Border, 2)
	}
	a := st.cam.ToWorld(Pt{})
	b := st.cam.ToWorld(Pt{X: float64(v.r.W), Y: float64(v.r.H)})
	vx := mx + 4 + float32((a.X-lo.X)*s)
	vy := my + 4 + float32((a.Y-lo.Y)*s)
	p.Border(ui.Rect{X: vx, Y: vy, W: float32((b.X - a.X) * s), H: float32((b.Y - a.Y) * s)}, v.t.Accent, 1, 2)
}

// bbox returns the world bounds around every node box.
func bbox(g *FlowGraph) (lo, hi Pt) {
	lo = Pt{X: g.Nodes[0].X, Y: g.Nodes[0].Y}
	hi = Pt{X: g.Nodes[0].X + g.Nodes[0].W, Y: g.Nodes[0].Y + g.Nodes[0].H}
	for _, n := range g.Nodes {
		lo.X = min(lo.X, n.X)
		lo.Y = min(lo.Y, n.Y)
		hi.X = max(hi.X, n.X+n.W)
		hi.Y = max(hi.Y, n.Y+n.H)
	}
	return lo, hi
}

// scale fits the graph bounds into the minimap.
func scale(lo, hi Pt) float64 {
	ex, ey := max(hi.X-lo.X, 1), max(hi.Y-lo.Y, 1)
	return min(float64(edMapW-8)/ex, float64(edMapH-8)/ey)
}

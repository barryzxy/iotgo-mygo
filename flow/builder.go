package flow

import "fmt"

// Builder 用属性调用写出画面，节点与连线逐个追加。每法返回同一 builder，
// 画面读成一句；方法所做即其名，省略处保留 palette 或 model 默认。
//
// 设节点外观的法作用于最近打开的节点，管线的法作用于最近打开的连线，
// 故连线之后可回到节点而无需再点名。
type Builder struct {
	doc   *Doc
	nIdx  int
	lIdx  int
	first error
}

// New 以画面单位启动给定尺寸的画面。尺寸由作者给定：1920×800 是常见板幅，
// 未声明尺寸的画面由 Doc 拒绝而非画在从未选择的板上。
func New(name string, width, height float32) *Builder {
	return &Builder{doc: &Doc{Name: name, Width: width, Height: height}, nIdx: -1, lIdx: -1}
}

// Background 设画布色（十六进制串）；省略则用 palette 的。
func (b *Builder) Background(color string) *Builder {
	b.doc.Background = color
	return b
}

// Node 打开该形状的节点并使后续调用写入其上。
func (b *Builder) Node(id string, shape ShapeKind) *Builder {
	b.doc.Nodes = append(b.doc.Nodes, Node{ID: id, Shape: shape})
	b.nIdx, b.lIdx = len(b.doc.Nodes)-1, -1
	return b
}

// node 是待写入的节点，或未打开时 nil 并记错。
func (b *Builder) node(what string) *Node {
	if b.nIdx < 0 {
		b.setErr(fmt.Errorf("flow: %s before a node is opened", what))
		return nil
	}
	return &b.doc.Nodes[b.nIdx]
}

// link 是待写入的连线。
func (b *Builder) link(what string) *Link {
	if b.lIdx < 0 {
		b.setErr(fmt.Errorf("flow: %s before a link is opened", what))
		return nil
	}
	return &b.doc.Links[b.lIdx]
}

func (b *Builder) setErr(err error) {
	if b.first == nil {
		b.first = err
	}
}

// At 以画面单位放置节点。
func (b *Builder) At(x, y, w, h float32) *Builder {
	if n := b.node("At"); n != nil {
		n.Box = Box{X: x, Y: y, W: w, H: h}
	}
	return b
}

// Title 为组件名，可含换行以手动折行。
func (b *Builder) Title(text string) *Builder {
	if n := b.node("Title"); n != nil {
		n.Title = text
	}
	return b
}

// TitleSize 以画面单位设标题字号。
func (b *Builder) TitleSize(size float32) *Builder {
	if n := b.node("TitleSize"); n != nil {
		n.TitleSize = size
	}
	return b
}

// Symbol 以自有单位 SVG 路径绘制节点，用于基元未覆盖的形状：天线、变压器等。
func (b *Builder) Symbol(data string, src Box) *Builder {
	n := b.node("Symbol")
	if n == nil {
		return b
	}
	n.Shape, n.SVG, n.SVGBox = ShapePath, data, src
	return b
}

// Dot 添加一行，显示标签及其 tag 所报状态。
func (b *Builder) Dot(label, tag string) *Builder {
	return b.row(Row{Label: label, Tag: tag, Kind: RowIndicator})
}

// Value 添加一行，显示标签及 tag 数值，按 format 打印（默认一位小数）并跟 unit。
func (b *Builder) Value(label, tag, format, unit string) *Builder {
	if format == "" {
		format = "%.1f"
	}
	return b.row(Row{Label: label, Tag: tag, Kind: RowValue, Format: format, Unit: unit})
}

// Text 添加一行，显示 tag 的文字表述。
func (b *Builder) Text(label, tag string) *Builder {
	return b.row(Row{Label: label, Tag: tag, Kind: RowText})
}

// Trend 类似 Value，行间绘制数值走势。保有历史的应用填充 Row.Trend；
// 尚无数据时画平线而非空白。
func (b *Builder) Trend(label, tag, format, unit string) *Builder {
	if format == "" {
		format = "%.1f"
	}
	return b.row(Row{Label: label, Tag: tag, Kind: RowTrend, Format: format, Unit: unit})
}

// Row 添加完整行，用于行来自应用已有数据而非上面三种便捷形状的画面。
func (b *Builder) Row(r Row) *Builder { return b.row(r) }

func (b *Builder) row(r Row) *Builder {
	n := b.node("a row")
	if n == nil {
		return b
	}
	n.Rows = append(n.Rows, r)
	return b
}

// Rows 设节点内行的布局。
func (b *Builder) Rows(layout RowLayout) *Builder {
	if n := b.node("Rows"); n != nil {
		n.RowLayout = layout
	}
	return b
}

// Status 设节点自身状态所来自的 tag；无自有 tag 的行显示它。
func (b *Builder) Status(tag string) *Builder {
	if n := b.node("Status"); n != nil {
		n.Tag = tag
	}
	return b
}

// Style 覆盖节点显示方式。
func (b *Builder) Style(s Style) *Builder {
	if n := b.node("Style"); n != nil {
		n.Style = s
	}
	return b
}

// RowStyle 覆盖最近添加行的显示。
func (b *Builder) RowStyle(s Style) *Builder {
	n := b.node("RowStyle")
	if n == nil || len(n.Rows) == 0 {
		return b
	}
	n.Rows[len(n.Rows)-1].Style = s
	return b
}

// Hidden 使节点、其行及相连管线不显示。
func (b *Builder) Hidden(hidden bool) *Builder {
	if n := b.node("Hidden"); n != nil {
		n.Hidden = hidden
	}
	return b
}

// Link 在两端端口间打开管线并使后续调用写入其上。Lead 的常见情形。
func (b *Builder) Link(fromNode string, fromSide Side, toNode string, toSide Side) *Builder {
	return b.Lead(Port{Node: fromNode, Side: fromSide}, Port{Node: toNode, Side: toSide})
}

// Lead 在明确给定的端口间打开管线，支路或天线馈线可从画布上的点起笔。
func (b *Builder) Lead(from, to Port) *Builder {
	b.doc.Links = append(b.doc.Links, Link{From: from, To: to})
	b.lIdx = len(b.doc.Links) - 1
	return b
}

// Via 使管线在画面单位的这些点转弯并停止自行路由。
func (b *Builder) Via(pts ...Point) *Builder {
	if l := b.link("Via"); l != nil {
		l.Via = append([]Point{}, pts...)
	}
	return b
}

// Route 设管线在端口间的寻路方式。
func (b *Builder) Route(kind RouteKind) *Builder {
	if l := b.link("Route"); l != nil {
		l.Route = kind
	}
	return b
}

// Flow 设沿管线移动的内容种类。
func (b *Builder) Flow(kind FlowKind) *Builder {
	if l := b.link("Flow"); l != nil {
		l.Flow = kind
	}
	return b
}

// Tag 设声明管线是否载流的 tag。
func (b *Builder) Tag(tag string) *Builder {
	if l := b.link("Tag"); l != nil {
		l.Tag = tag
	}
	return b
}

// Paint 覆盖管线显示。
func (b *Builder) Paint(s LinkStyle) *Builder {
	if l := b.link("Paint"); l != nil {
		l.Style = s
	}
	return b
}

// Doc 完成画面并检查：重复 ID、悬空管线、数字无打印余地等。
func (b *Builder) Doc() (*Doc, error) {
	if b.first != nil {
		return nil, b.first
	}
	if err := b.doc.Validate(); err != nil {
		return nil, err
	}
	return b.doc, nil
}

// MustDoc 用于写入程序的可靠画面，错误即作者仍可见的 bug。
func (b *Builder) MustDoc() *Doc {
	doc, err := b.Doc()
	if err != nil {
		panic(err)
	}
	return doc
}

// PointAt 是画布上的点而非节点上的端口。
func PointAt(x, y float32) Port { return Port{At: &Point{X: x, Y: y}} }

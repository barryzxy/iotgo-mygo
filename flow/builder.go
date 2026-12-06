package flow

import "fmt"

// Builder writes a screen out of property calls, each node or link after
// the next. It returns the same builder from every method, so a screen
// reads as one sentence; what a method does is what it names, and what it
// leaves out keeps the palette's or the model's default.
//
// The methods that set a node's own look work on the node last opened,
// those for a pipe on the link last opened,
// so a screen can go back to a
// node after a link without naming it again.
type Builder struct {
	doc   *Doc
	nIdx  int
	lIdx  int
	first error
}

// New starts a screen of the given size in the screen's own units. The size
// is the author's to give: 1920x800 is the board these screens come in, but
// a screen that says nothing about its size is refused by Doc rather than
// drawn on one it never chose.
func New(name string, width, height float32) *Builder {
	return &Builder{doc: &Doc{Name: name, Width: width, Height: height}, nIdx: -1, lIdx: -1}
}

// Background sets the canvas color, as a hex string; left alone, the
// palette's shows.
func (b *Builder) Background(color string) *Builder {
	b.doc.Background = color
	return b
}

// Node opens a node of that shape and makes it the one the next calls
// write to.
func (b *Builder) Node(id string, shape ShapeKind) *Builder {
	b.doc.Nodes = append(b.doc.Nodes, Node{ID: id, Shape: shape})
	b.nIdx, b.lIdx = len(b.doc.Nodes)-1, -1
	return b
}

// node is the node the calls write to, or nil with the error saying none
// was opened.
func (b *Builder) node(what string) *Node {
	if b.nIdx < 0 {
		b.setErr(fmt.Errorf("flow: %s before a node is opened", what))
		return nil
	}
	return &b.doc.Nodes[b.nIdx]
}

// link is the link the calls write to.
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

// At places the node, in the screen's units.
func (b *Builder) At(x, y, w, h float32) *Builder {
	if n := b.node("At"); n != nil {
		n.Box = Box{X: x, Y: y, W: w, H: h}
	}
	return b
}

// Title is the component's name, which may hold newlines to wrap by hand.
func (b *Builder) Title(text string) *Builder {
	if n := b.node("Title"); n != nil {
		n.Title = text
	}
	return b
}

// TitleSize sets its size in the screen's units.
func (b *Builder) TitleSize(size float32) *Builder {
	if n := b.node("TitleSize"); n != nil {
		n.TitleSize = size
	}
	return b
}

// Symbol draws the node as SVG path data given in its own units, for a
// shape no primitive covers: an antenna, a transformer.
func (b *Builder) Symbol(data string, src Box) *Builder {
	n := b.node("Symbol")
	if n == nil {
		return b
	}
	n.Shape, n.SVG, n.SVGBox = ShapePath, data, src
	return b
}

// Dot adds a row showing a label and the state its tag reports.
func (b *Builder) Dot(label, tag string) *Builder {
	return b.row(Row{Label: label, Tag: tag, Kind: RowIndicator})
}

// Value adds a row showing a label and the number its tag reports, printed
// by format, which defaults to one decimal, and followed by its unit.
func (b *Builder) Value(label, tag, format, unit string) *Builder {
	if format == "" {
		format = "%.1f"
	}
	return b.row(Row{Label: label, Tag: tag, Kind: RowValue, Format: format, Unit: unit})
}

// Text adds a row showing what its tag says in words.
func (b *Builder) Text(label, tag string) *Builder {
	return b.row(Row{Label: label, Tag: tag, Kind: RowText})
}

// Trend adds a row like Value, with the shape its number has been making drawn
// between the two. The app that keeps the history fills Row.Trend in; a row
// with nothing in it yet draws a flat line rather than nothing.
func (b *Builder) Trend(label, tag, format, unit string) *Builder {
	if format == "" {
		format = "%.1f"
	}
	return b.row(Row{Label: label, Tag: tag, Kind: RowTrend, Format: format, Unit: unit})
}

// Row adds a row given whole, for a
// screen whose lines come out of data the
// app already has rather than out of the three shapes the calls above write.
func (b *Builder) Row(r Row) *Builder { return b.row(r) }

func (b *Builder) row(r Row) *Builder {
	n := b.node("a row")
	if n == nil {
		return b
	}
	n.Rows = append(n.Rows, r)
	return b
}

// Rows sets how the node's rows sit inside it.
func (b *Builder) Rows(layout RowLayout) *Builder {
	if n := b.node("Rows"); n != nil {
		n.RowLayout = layout
	}
	return b
}

// Status sets the tag the node's own state comes from, which a row with no
// tag of its own shows.
func (b *Builder) Status(tag string) *Builder {
	if n := b.node("Status"); n != nil {
		n.Tag = tag
	}
	return b
}

// Style overrides how the node shows.
func (b *Builder) Style(s Style) *Builder {
	if n := b.node("Style"); n != nil {
		n.Style = s
	}
	return b
}

// RowStyle overrides how the row last added shows.
func (b *Builder) RowStyle(s Style) *Builder {
	n := b.node("RowStyle")
	if n == nil || len(n.Rows) == 0 {
		return b
	}
	n.Rows[len(n.Rows)-1].Style = s
	return b
}

// Hidden leaves the node, its rows and every pipe at it off the screen.
func (b *Builder) Hidden(hidden bool) *Builder {
	if n := b.node("Hidden"); n != nil {
		n.Hidden = hidden
	}
	return b
}

// Link opens a pipe between two of the screen's ports and makes it the one
// the next calls write to. It is the common case of Lead.
func (b *Builder) Link(fromNode string, fromSide Side, toNode string, toSide Side) *Builder {
	return b.Lead(Port{Node: fromNode, Side: fromSide}, Port{Node: toNode, Side: toSide})
}

// Lead opens a pipe between ports given outright, so a branch line drawn
// inside a frame or an antenna's feed can start at a place on the canvas.
func (b *Builder) Lead(from, to Port) *Builder {
	b.doc.Links = append(b.doc.Links, Link{From: from, To: to})
	b.lIdx = len(b.doc.Links) - 1
	return b
}

// Via makes the pipe turn at these places, in the screen's units, and stop
// routing itself.
func (b *Builder) Via(pts ...Point) *Builder {
	if l := b.link("Via"); l != nil {
		l.Via = append([]Point{}, pts...)
	}
	return b
}

// Route sets how the pipe finds its way between its ports.
func (b *Builder) Route(kind RouteKind) *Builder {
	if l := b.link("Route"); l != nil {
		l.Route = kind
	}
	return b
}

// Flow sets what moves along the pipe.
func (b *Builder) Flow(kind FlowKind) *Builder {
	if l := b.link("Flow"); l != nil {
		l.Flow = kind
	}
	return b
}

// Tag sets the tag saying whether the pipe is live.
func (b *Builder) Tag(tag string) *Builder {
	if l := b.link("Tag"); l != nil {
		l.Tag = tag
	}
	return b
}

// Paint overrides how the pipe shows.
func (b *Builder) Paint(s LinkStyle) *Builder {
	if l := b.link("Paint"); l != nil {
		l.Style = s
	}
	return b
}

// Doc finishes the screen and checks what it says: an ID used twice, a
// pipe ending nowhere, a number printed with no room for it.
func (b *Builder) Doc() (*Doc, error) {
	if b.first != nil {
		return nil, b.first
	}
	if err := b.doc.Validate(); err != nil {
		return nil, err
	}
	return b.doc, nil
}

// MustDoc is Doc for a screen written into the program, where a wrong one
// is a bug the author is still looking at.
func (b *Builder) MustDoc() *Doc {
	doc, err := b.Doc()
	if err != nil {
		panic(err)
	}
	return doc
}

// PointAt is a port at a place on the canvas rather than on a node.
func PointAt(x, y float32) Port { return Port{At: &Point{X: x, Y: y}} }

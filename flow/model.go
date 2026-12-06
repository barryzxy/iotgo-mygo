package flow

import (
	"fmt"
	"strings"
)

// Box is a rectangle in the screen's own units.
type Box struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
	W float32 `json:"w"`
	H float32 `json:"h"`
}

// Right and Bottom are where the box ends.
func (b Box) Right() float32  { return b.X + b.W }
func (b Box) Bottom() float32 { return b.Y + b.H }

// Center is the middle of the box.
func (b Box) Center() Point { return Point{b.X + b.W/2, b.Y + b.H/2} }

// Point is a place in the screen's units.
type Point struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
}

// ShapeKind is the outline a node draws, fills and answers hits with.
type ShapeKind int

const (
	// ShapeRect is a plain rectangle: the zero value, so a node that says
	// nothing about its shape is one.
	ShapeRect ShapeKind = iota
	// ShapeRectRound is a rectangle with the palette's corner radius.
	ShapeRectRound
	// ShapeTriangle points right, as an amplifier stage.
	ShapeTriangle
	// ShapeTriangleUp points up.
	ShapeTriangleUp
	// ShapeTrapezoid is narrow at the right, as a filter or a horn.
	ShapeTrapezoid
	// ShapeDiamond is a rhombus, for switches and decisions.
	ShapeDiamond
	// ShapeCircle is an ellipse filling the box.
	ShapeCircle
	// ShapeGroup is a light frame around sub-items, with its title on top.
	ShapeGroup
	// ShapePath draws SVG path data, for symbols no primitive covers: an
	// antenna, a transformer. Node.SVG holds the data.
	ShapePath
)

// Side is where a port sits on its node's box.
type Side int

const (
	SideLeft Side = iota
	SideRight
	SideTop
	SideBottom
	// SideCenter is the middle, for a lead that comes out of nowhere.
	SideCenter
)

// RowKind is what one row of a node's list shows.
type RowKind int

const (
	// RowIndicator is a label with a state dot: the zero value.
	RowIndicator RowKind = iota
	// RowValue is a label with a number, by the row's Format and Unit.
	RowValue
	// RowText is a label with a text value, or the label alone.
	RowText
	// RowTrend is a RowValue with the recent shape of its number drawn
	// beside it: the same label and reading, plus the direction it has been
	// going in.
	RowTrend
)

// RowLayout is how a node's rows sit inside it.
type RowLayout int

const (
	// RowStack puts one row under the next, the label at the start and its
	// dot at the end: the zero value.
	RowStack RowLayout = iota
	// RowGrid spreads them over as many columns as fit, as the "external,
	// wind, door" row under a lock's frame.
	RowGrid
	// RowBracket sets them side by side under a branch line, each taking an
	// equal share of the width, which is how an interlock's row reads as one
	// check with several conditions rather than as several checks.
	RowBracket
)

// RouteKind is how a link finds its way between two ports.
type RouteKind int

const (
	// RouteStraight joins the two ports as the crow flies: the zero value,
	// and the way a pipe is drawn on these screens, since a line that only
	// goes where its ports are is easier to trace with the eye.
	RouteStraight RouteKind = iota
	// RouteOrthogonal runs along the axes with rounded corners, for a pipe
	// that has to leave a side square and must not cut across whatever
	// stands between the two ports.
	RouteOrthogonal
)

// FlowKind is what moves along a link.
type FlowKind int

const (
	// FlowNone leaves the link a still pipe: the zero value.
	FlowNone FlowKind = iota
	// FlowForward runs dashes from From to To.
	FlowForward
	// FlowBackward runs them the other way.
	FlowBackward
	// FlowPulse sends one dash back and forth, as a check or an interlock
	// being polled.
	FlowPulse
	// FlowGlow runs a bright head with a fading tail along the pipe, the
	// effect that says something is going down the line now rather than
	// that the line could carry it.
	FlowGlow
)

// ArrowMode is which ends of a link get an arrowhead.
type ArrowMode int

const (
	// ArrowAuto draws one at To when the link flows: the zero value.
	ArrowAuto ArrowMode = iota
	// ArrowAlways draws one at To whatever the flow.
	ArrowAlways
	// ArrowBoth draws them at both ends.
	ArrowBoth
	// ArrowNever draws none.
	ArrowNever
)

// State is what a tag says a part of the screen is doing.
type State int

const (
	// StateUnknown is no value, or one too old to trust: drawn grey.
	StateUnknown State = iota
	// StateOff is de-energised, idle: dim.
	StateOff
	// StateOn is running as it should.
	StateOn
	// StateWarn is running outside its comfortable range.
	StateWarn
	// StateAlarm is a condition the operator must act on.
	StateAlarm
	// StateFault is something broken: a blown stage, a bad conversion.
	StateFault
)

// String names the state for logs and tests.
func (s State) String() string {
	switch s {
	case StateOff:
		return "off"
	case StateOn:
		return "on"
	case StateWarn:
		return "warn"
	case StateAlarm:
		return "alarm"
	case StateFault:
		return "fault"
	}
	return "unknown"
}

// Style overrides how a node or a row shows, in colors written as
// "#rgb", "#rgba", "#rrggbb" or "#rrggbbaa". Every field left at its zero
// value follows the palette, so a screen says only what it means to change.
type Style struct {
	Fill        string  `json:"fill,omitempty"`
	Border      string  `json:"border,omitempty"`
	Text        string  `json:"text,omitempty"`
	Radius      float32 `json:"radius,omitempty"`
	BorderWidth float32 `json:"borderWidth,omitempty"`
}

// LinkStyle overrides how a link shows.
type LinkStyle struct {
	Color  string    `json:"color,omitempty"`
	Live   string    `json:"live,omitempty"` // the flowing part, and an energised still line
	Width  float32   `json:"width,omitempty"`
	Dash   []float32 `json:"dash,omitempty"` // a still line's pattern, in the screen's units
	Arrows ArrowMode `json:"arrows,omitempty"`
}

// Node is one box, symbol or frame of the screen.
type Node struct {
	// ID names the node, unique in the Doc: it is the element's key and
	// what callbacks and View.RevealTo carry.
	ID string `json:"id"`
	// Shape is its outline; SVG and SVGBox matter only for ShapePath.
	Shape ShapeKind `json:"shape,omitempty"`
	// SVG is path data, as an SVG's d attribute, for ShapePath.
	SVG string `json:"svg,omitempty"`
	// SVGBox is the range that data is drawn in, which the view maps onto
	// Box; a 24x24 icon's box is Box{W: 24, H: 24}. It is always written:
	// a screen's file says every field of every part, whether or not it
	// matters to this one, so a reader never has to guess what leaving one
	// out meant.
	SVGBox Box `json:"svgBox"`

	Box Box `json:"box"`
	// Title is the component's name. It may hold newlines, as a narrow
	// stage whose label wraps by hand.
	Title string `json:"title,omitempty"`
	// TitleSize is its text size in the screen's units; zero uses the
	// palette's.
	TitleSize float32 `json:"titleSize,omitempty"`
	// Rows are the labels and states listed inside it.
	Rows []Row `json:"rows,omitempty"`
	// RowLayout is how those rows sit.
	RowLayout RowLayout `json:"rowLayout,omitempty"`
	// Tag is where the node's own state comes from; a row with no tag of
	// its own shows this one.
	Tag   string `json:"tag,omitempty"`
	Style Style  `json:"style"`
	// Hidden leaves out the node, its rows and every link at it.
	Hidden bool `json:"hidden,omitempty"`
}

// Row is one line of a node's list.
type Row struct {
	Label string `json:"label,omitempty"`
	// Tag is where its value comes from; empty falls back to the node's.
	Tag  string  `json:"tag,omitempty"`
	Kind RowKind `json:"kind,omitempty"`
	Unit string  `json:"unit,omitempty"`
	// Format is a float verb for a RowValue, such as "%.1f".
	Format string `json:"format,omitempty"`
	// Trend is the shape a RowTrend's number has been making, oldest first.
	// The screen draws it and thinks nothing of it: the app that keeps the
	// history is what fills it in, and a row with none draws a flat line.
	Trend []float64 `json:"trend,omitempty"`
	Style Style     `json:"style"`
}

// Port is one end of a link: a
// node's side, or a place on the canvas.
type Port struct {
	// Node is a node's ID, and Side where on it the link starts.
	Node string `json:"node,omitempty"`
	Side Side   `json:"side,omitempty"`
	// At is a place on the canvas, for a
	// lead with no node of its own: the
	// branch lines inside a lock's frame, an antenna's feed.
	At *Point `json:"at,omitempty"`
}

// Link is a pipe or lead between two ports.
type Link struct {
	// ID is optional; it names the link for nothing but a screen's own
	// bookkeeping, and need not be unique.
	ID   string `json:"id,omitempty"`
	From Port   `json:"from"`
	To   Port   `json:"to"`
	// Via are places the link runs through, in the screen's units; given
	// any, the link stops routing and only turns there.
	Via   []Point   `json:"via,omitempty"`
	Route RouteKind `json:"route,omitempty"`
	Flow  FlowKind  `json:"flow,omitempty"`
	// Tag is what says whether the link is live; empty means live
	// whenever its flow is not FlowNone.
	Tag   string    `json:"tag,omitempty"`
	Style LinkStyle `json:"style"`
}

// Doc is a whole screen: its parts, their leads and their size.
type Doc struct {
	// Name titles the screen, for its accessibility description.
	Name string `json:"name"`
	// Width and Height are the screen's units, the box a view fits itself
	// into. 1920x800 is the board these screens come in, but the author
	// says which board it is drawn on: a screen with no size is refused by
	// Validate rather than silently given someone else's.
	Width  float32 `json:"width"`
	Height float32 `json:"height"`
	// Background is the canvas color; empty follows the palette.
	Background string `json:"background,omitempty"`

	Nodes []Node `json:"nodes,omitempty"`
	Links []Link `json:"links,omitempty"`

	// hist remembers the states an editor passed through on the way here. It
	// is no part of a screen's file: a save writes the screen, not the road
	// taken to it.
	hist *History[[]byte]
}

// NodeByID returns the node with that ID, or nil.
func (d *Doc) NodeByID(id string) *Node {
	for i := range d.Nodes {
		if d.Nodes[i].ID == id {
			return &d.Nodes[i]
		}
	}
	return nil
}

// VisibleNodes are the nodes a view draws, in the order they were written.
func (d *Doc) VisibleNodes() []Node {
	out := make([]Node, 0, len(d.Nodes))
	for _, n := range d.Nodes {
		if !n.Hidden {
			out = append(out, n)
		}
	}
	return out
}

// touches reports whether the link has an end at that node.
func (l *Link) touches(id string) bool { return l.From.Node == id || l.To.Node == id }

// VisibleLinks are the links a view draws: those with both ends showing.
func (d *Doc) VisibleLinks() []Link {
	out := make([]Link, 0, len(d.Links))
	for _, l := range d.Links {
		if l.From.Node != "" {
			if n := d.NodeByID(l.From.Node); n == nil || n.Hidden {
				continue
			}
		}
		if l.To.Node != "" {
			if n := d.NodeByID(l.To.Node); n == nil || n.Hidden {
				continue
			}
		}
		out = append(out, l)
	}
	return out
}

// Validate checks what would otherwise only show up as a missing shape or a
// wrong number while the view paints: a screen is worth failing early.
func (d *Doc) Validate() error {
	if d.Width <= 0 || d.Height <= 0 {
		return fmt.Errorf("flow: screen %q has no size", d.Name)
	}
	seen := make(map[string]bool, len(d.Nodes))
	for _, n := range d.Nodes {
		switch {
		case n.ID == "":
			return fmt.Errorf("flow: a node has no ID")
		case seen[n.ID]:
			return fmt.Errorf("flow: duplicate node ID %q", n.ID)
		case n.Box.W <= 0 || n.Box.H <= 0:
			return fmt.Errorf("flow: node %q has no size", n.ID)
		case n.Shape == ShapePath && !symbolOK(n.SVG):
			return fmt.Errorf("flow: node %q is a path with no data that reads", n.ID)
		case n.Shape == ShapePath && (n.SVGBox.W <= 0 || n.SVGBox.H <= 0):
			return fmt.Errorf("flow: node %q has a path with no box to fit", n.ID)
		}
		seen[n.ID] = true
		for _, r := range n.Rows {
			if r.Kind == RowValue && r.Format != "" && !formatOK(r.Format) {
				return fmt.Errorf("flow: node %q row %q has format %q, which is not one number", n.ID, r.Label, r.Format)
			}
		}
	}
	for _, l := range d.Links {
		for _, p := range [2]Port{l.From, l.To} {
			if p.At != nil {
				continue
			}
			if p.Node == "" {
				return fmt.Errorf("flow: a link has an end with neither a node nor a place")
			}
			if d.NodeByID(p.Node) == nil {
				return fmt.Errorf("flow: a link ends at %q, which is not a node of this screen", p.Node)
			}
		}
	}
	return nil
}

// formatOK reports whether a format prints exactly one number: a row's
// format comes from a screen's author, and a wrong verb would print into
// the screen at runtime.
func formatOK(format string) bool {
	return !strings.Contains(fmt.Sprintf(format, 1.5), "%!")
}

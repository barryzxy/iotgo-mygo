package flow

import (
	"fmt"
	"strings"
	"testing"
)

func TestBuilderWritesWhatItIsGiven(t *testing.T) {
	doc, err := New("Transmitter", 1920, 800).
		Background("#0b1220").
		Node("osc", ShapeRectRound).At(20, 40, 150, 110).Title("Oscillator").TitleSize(17).
		Dot("+15V", "osc.p15").
		Value("Output", "osc.db", "%.1f", "dBm").
		Row(Row{Label: "Mode", Tag: "osc.mode", Kind: RowText}).
		Trend("History", "osc.db", "", "").
		Status("osc.state").
		Node("buf", ShapeTriangle).At(210, 30, 200, 140).Title("Buffer").
		Style(Style{Fill: "#223"}).
		Hidden(true).
		Node("ant", ShapeRect).At(600, 30, 80, 80).
		Symbol("M0 0 H24 V24 H0 Z", Box{W: 24, H: 24}).
		Link("osc", SideRight, "buf", SideLeft).Flow(FlowForward).Tag("link.main").Paint(LinkStyle{Width: 6}).
		Lead(PointAt(620, 110), PointAt(640, 200)).Route(RouteOrthogonal).
		Doc()
	if err != nil {
		t.Fatalf("Doc: %v", err)
	}

	if doc.Width != 1920 || doc.Background != "#0b1220" {
		t.Errorf("screen = %vx%v %q", doc.Width, doc.Height, doc.Background)
	}
	osc := doc.NodeByID("osc")
	if osc == nil {
		t.Fatal("the node named osc is not in the screen")
	}
	if osc.Shape != ShapeRectRound || osc.Box != (Box{X: 20, Y: 40, W: 150, H: 110}) {
		t.Errorf("osc shape %v box %v", osc.Shape, osc.Box)
	}
	if osc.Title != "Oscillator" || osc.TitleSize != 17 || osc.Tag != "osc.state" {
		t.Errorf("osc title %q size %v tag %q", osc.Title, osc.TitleSize, osc.Tag)
	}
	if len(osc.Rows) != 4 {
		t.Fatalf("osc has %d rows, want the dot, the number, the words and the trend", len(osc.Rows))
	}
	if got := osc.Rows[0]; got.Kind != RowIndicator || got.Label != "+15V" || got.Tag != "osc.p15" {
		t.Errorf("row = %+v, want an indicator reading osc.p15", got)
	}
	if got := osc.Rows[1]; got.Kind != RowValue || got.Format != "%.1f" || got.Unit != "dBm" {
		t.Errorf("row = %+v, want a number to one decimal in dBm", got)
	}
	if got := osc.Rows[2]; got.Kind != RowText || got.Label != "Mode" || got.Tag != "osc.mode" {
		t.Errorf("row = %+v, want the words osc.mode reports", got)
	}
	if got := osc.Rows[3]; got.Kind != RowTrend || got.Format != "%.1f" || len(got.Trend) != 0 {
		t.Errorf("row = %+v, want a trend to one decimal with nothing drawn yet", got)
	}
	if buf := doc.NodeByID("buf"); !buf.Hidden || buf.Style.Fill != "#223" {
		t.Errorf("buf = %+v, want it hidden with its own fill", buf)
	}
	if ant := doc.NodeByID("ant"); ant.Shape != ShapePath || ant.SVGBox.W != 24 {
		t.Errorf("ant = %+v, want the symbol and the units its data is drawn in", ant)
	}

	if len(doc.Links) != 2 {
		t.Fatalf("%d links, want the pipe and the lead", len(doc.Links))
	}
	main := doc.Links[0]
	if main.From != (Port{Node: "osc", Side: SideRight}) || main.Flow != FlowForward || main.Tag != "link.main" {
		t.Errorf("link = %+v", main)
	}
	if main.Style.Width != 6 {
		t.Errorf("link width = %v, want the style's", main.Style.Width)
	}
	// A pipe that says nothing about its route goes straight: the way these
	// screens draw a line, and so the model's zero value.
	if main.Route != RouteStraight {
		t.Errorf("link route = %v, want the straight one a screen gets for asking nothing", main.Route)
	}
	lead := doc.Links[1]
	if lead.From.At == nil || lead.To.At == nil || lead.Route != RouteOrthogonal {
		t.Errorf("lead = %+v, want both ends at a place on the canvas", lead)
	}
	// What the screen never says stays unset, so the palette answers.
	if lead.Flow != FlowNone || lead.Style.Width != 0 || osc.Style.Radius != 0 {
		t.Error("an unset property came out as something other than nothing")
	}
}

func TestBuilderKeepsEveryNodeItAdded(t *testing.T) {
	// Adding a node can move the slice the builder is writing into; a
	// title written after the tenth node once landed in the array the
	// builder stopped looking at.
	b := New("Many", 1920, 800)
	for i := range 40 {
		b.Node(fmt.Sprintf("n%d", i), ShapeRect).At(float32(i*10), 0, 20, 20).Title("stage")
	}
	doc, err := b.Doc()
	if err != nil {
		t.Fatalf("Doc: %v", err)
	}
	if len(doc.Nodes) != 40 {
		t.Fatalf("%d nodes", len(doc.Nodes))
	}
	for i, n := range doc.Nodes {
		if n.Title != "stage" || n.Box.X != float32(i*10) || n.Box.W != 20 {
			t.Errorf("node %d = %+v, want its title and place kept", i, n)
		}
	}
}

func TestDocRefusesWhatCannotDraw(t *testing.T) {
	for _, tt := range []struct {
		name string
		b    *Builder
		want string
	}{
		{"no size", New("x", 0, 0).Node("a", ShapeRect).At(0, 0, 10, 10), "no size"},
		{"duplicate ID", New("x", 100, 100).Node("a", ShapeRect).At(0, 0, 10, 10).
			Node("a", ShapeRect).At(0, 0, 10, 10), "duplicate"},
		{"unsized node", New("x", 100, 100).Node("a", ShapeRect), "no size"},
		{"dangling end", New("x", 100, 100).Node("a", ShapeRect).At(0, 0, 10, 10).
			Link("a", SideRight, "gone", SideLeft), "not a node"},
		{"no port at all", New("x", 100, 100).Node("a", ShapeRect).At(0, 0, 10, 10).
			Lead(Port{Node: "a"}, Port{}), "neither a node"},
		{"bad format", New("x", 100, 100).Node("a", ShapeRect).At(0, 0, 10, 10).
			Value("w", "a.w", "%.1f %d", ""), "not one number"},
		{"path with no data", New("x", 100, 100).Node("a", ShapePath).At(0, 0, 10, 10), "no data"},
		{"row before a node", New("x", 100, 100).Dot("l", "t"), "before a node"},
		{"flow before a link", New("x", 100, 100).Node("a", ShapeRect).At(0, 0, 10, 10).
			Flow(FlowForward), "before a link"},
	} {
		if _, err := tt.b.Doc(); err == nil {
			t.Errorf("%s: Doc said nothing was wrong", tt.name)
		} else if !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %q, want it to mention %q", tt.name, err, tt.want)
		}
	}
}

func TestMustDocPanicsOnABrokenScreen(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("MustDoc returned a screen it should have refused")
		}
	}()
	New("x", 0, 0).MustDoc()
}

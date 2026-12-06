package flow

import (
	"reflect"
	"strings"
	"testing"
)

// A screen is data, so the one written out
// and read back has to be the one
// that went in: a symbol's path data and
// the box it is drawn in, the place
// on the canvas a lead starts at, the via points it turns at, the styles
// that change something and the ones that change nothing.
func TestDocRoundTripsThroughJSON(t *testing.T) {
	doc := New("Board", 640, 200).Background("#101418").
		Node("amp", ShapeTriangle).At(10, 10, 180, 180).Title("Driver\nstage").TitleSize(14).
		Status("amp.state").Style(Style{Fill: "#222233", Radius: 3}).
		Dot("Run", "amp.run").RowStyle(Style{Text: "#aabbcc"}).
		Value("Out", "amp.out", "%.1f", "V").
		Row(Row{Label: "Tide", Tag: "amp.tide", Kind: RowTrend, Format: "%.0f", Unit: "cm", Trend: []float64{2, 5, 4}}).
		Rows(RowGrid).
		Node("ant", ShapePath).At(220, 10, 120, 180).Title("Antenna").Symbol("M 0 0 L 24 24", Box{W: 24, H: 24}).
		Node("frame", ShapeGroup).At(360, 10, 200, 180).Title("Lock").Rows(RowBracket).
		Dot("A", "lock.a").Dot("B", "lock.b").
		Node("gone", ShapeRect).At(10, 10, 20, 20).Title("Off the screen").Hidden(true).
		Link("amp", SideRight, "ant", SideLeft).Flow(FlowGlow).Tag("line.state").
		Paint(LinkStyle{Color: "#ff0000", Live: "#00ff00", Width: 3, Dash: []float32{6, 4}, Arrows: ArrowBoth}).
		Lead(Port{Node: "frame", Side: SideTop}, PointAt(300, 5)).Route(RouteOrthogonal).
		Via(Point{X: 1, Y: 2}, Point{X: 3, Y: 4}).
		MustDoc()
	data, err := doc.JSON()
	if err != nil {
		t.Fatal(err)
	}
	// The names a screen is written with and the numbers its parts are put
	// at are both in the file, which is what makes it worth sending to a
	// plant instead of only keeping in the program.
	for _, want := range []string{`"schemaVersion": 1`, "Driver\\nstage", "M 0 0 L 24 24", `"hidden": true`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("the file does not say %s", want)
		}
	}
	back, err := LoadDoc(data)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, doc) {
		t.Errorf("the screen came back different:\n got %+v\nwant %+v", back, doc)
	}
}

// A file that is not this shape, or
// that holds a screen that could not be
// drawn, is refused at the door: half a
// screen read as a whole one is worse
// than no screen.
func TestLoadDocRefusesWhatItCannotRead(t *testing.T) {
	const tiny = `{"name":"a","width":10,"height":10}`
	for _, tc := range []struct{ name, data string }{
		{"no schema", `{"doc":` + tiny + `}`},
		{"another schema", `{"schemaVersion":9,"doc":` + tiny + `}`},
		{"no screen in it", `{"schemaVersion":1}`},
		{"a screen with no size", `{"schemaVersion":1,"doc":{"name":"a"}}`},
		{"a pipe ending at nothing", `{"schemaVersion":1,"doc":{"name":"a","width":10,"height":10,` +
			`"links":[{"from":{"node":"a"},"to":{"node":"b"}}]}}`},
		{"two nodes with one name", `{"schemaVersion":1,"doc":{"name":"a","width":10,"height":10,` +
			`"nodes":[{"id":"n","box":{"x":0,"y":0,"w":1,"h":1}},{"id":"n","box":{"x":0,"y":0,"w":1,"h":1}}]}}`},
	} {
		if _, err := LoadDoc([]byte(tc.data)); err == nil {
			t.Errorf("%s: the file was read anyway", tc.name)
		}
	}
}

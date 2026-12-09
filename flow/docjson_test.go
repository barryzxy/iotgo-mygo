package flow

import (
	"reflect"
	"strings"
	"testing"
)

// TestDocRoundTripsThroughJSON 验画面经 JSON 写出读回与入参一致：
// symbol 路径与框、连线起止、拐点、有效与无效样式等。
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
	// 文件名与部件坐标都进文件，才值得下发车间而非只留在程序里。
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

// TestLoadDocRefusesWhatItCannotRead 验非本格式或无法绘制的画面在入口拒绝。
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

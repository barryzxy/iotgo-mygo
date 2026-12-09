package flow

import (
	"testing"
	"time"
)

var testNow = time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC)

func countingResolver(have map[string]Value) (Resolver, *int) {
	calls := new(int)
	return func(tag string) (Value, bool) {
		*calls++
		v, ok := have[tag]
		return v, ok
	}, calls
}

// TestValuesAsksEachTagOnce 验同一 tag 在一轮构建中只解析一次。
func TestValuesAsksEachTagOnce(t *testing.T) {
	res, calls := countingResolver(map[string]Value{
		"a": {State: StateOn, Valid: true},
	})
	v := newData(res, nil, 0, testNow)
	for range 3 {
		if got := v.value("a"); got.State != StateOn {
			t.Fatalf("a = %v, want on", got)
		}
		v.value("b")
	}
	if *calls != 2 {
		t.Errorf("resolver called %d times, want once per tag of the build", *calls)
	}
}

// TestMissingInvalidAndStaleAllReadUnknown 验缺失、无效、过期均不当有效量显示。
func TestMissingInvalidAndStaleAllReadUnknown(t *testing.T) {
	// 无应答 tag、Invalid 与超时未刷新的一分钟内都应是 unknown。
	res, _ := countingResolver(map[string]Value{
		"off":   {State: StateOff, Valid: true},
		"bad":   {State: StateOn, Valid: false},
		"stale": {State: StateOn, Valid: true, Updated: testNow.Add(-2 * time.Minute)},
		"fresh": {State: StateOn, Valid: true, Updated: testNow.Add(-10 * time.Second)},
	})
	v := newData(res, nil, time.Minute, testNow)
	for _, tt := range []struct {
		tag  string
		want State
	}{
		{"gone", StateUnknown},
		{"bad", StateUnknown},
		{"stale", StateUnknown},
		{"off", StateOff},
		{"fresh", StateOn},
	} {
		if got := stateOf(v.value(tt.tag)); got != tt.want {
			t.Errorf("stateOf(%q) = %v, want %v", tt.tag, got, tt.want)
		}
	}
	// 空 tag 不查询。
	if got := v.value(""); got.Valid || got.State != StateUnknown {
		t.Errorf("no tag = %+v, want nothing to show", got)
	}
}

// TestSnapshotAnswersBeforeTheResolver 验 Snapshot 优先于 Resolver。
func TestSnapshotAnswersBeforeTheResolver(t *testing.T) {
	res, calls := countingResolver(map[string]Value{"a": {State: StateWarn, Valid: true}})
	v := newData(res, Snapshot{"a": {State: StateAlarm, Valid: true}}, 0, testNow)
	if got := v.value("a"); got.State != StateAlarm {
		t.Errorf("a = %v, want the pushed snapshot ahead of what is asked", got)
	}
	if *calls != 0 {
		t.Errorf("resolver called %d times, want the snapshot to answer first", *calls)
	}
	// Snapshot 未覆盖的 tag 仍回退 Resolver。
	if got := v.value("b"); got.Valid {
		t.Error("a tag neither source answers came back valid")
	}
}

// TestNumberAndUnits 验 number 格式化、单位空格与无效/坏格式。
func TestNumberAndUnits(t *testing.T) {
	if got := number(Value{Number: 15.23, Valid: true}, "%.1f", "dBm"); got != "15.2 dBm" {
		t.Errorf("number = %q", got)
	}
	if got := number(Value{Number: 3, Valid: true}, "%.0f", "V"); got != "3 V" {
		t.Errorf("number = %q, want the unit after a space", got)
	}
	if got := number(Value{Number: 3, Valid: true}, "", ""); got != "3.0" {
		t.Errorf("number = %q, want one decimal when the row says nothing", got)
	}
	if got := number(Value{Number: 3}, "%.1f", "V"); got == "3.0 V" {
		t.Error("an invalid value printed its number as if it were live")
	}
	// 手填格式与 float 不符时显示 --。
	if got := number(Value{Number: 3, Valid: true}, "%d", "V"); got != "--" {
		t.Errorf("number = %q, want a dash rather than the formatter's complaint", got)
	}
}

// TestLivePipeFollowsItsTagOrItsFlow 验 live 看 Flow 与 tag 的组合规则。
func TestLivePipeFollowsItsTagOrItsFlow(t *testing.T) {
	res, _ := countingResolver(map[string]Value{
		"link.on":  {State: StateOn, Valid: true},
		"link.off": {State: StateOff, Valid: true},
	})
	v := newData(res, nil, 0, testNow)
	// 声明载流的动，tag 停则停；无 Flow 时 tag 可单独亮起。
	for _, tt := range []struct {
		l    Link
		want bool
	}{
		{Link{Flow: FlowForward}, true},
		{Link{Flow: FlowPulse}, true},
		{Link{}, false},
		{Link{Flow: FlowForward, Tag: "link.off"}, false},
		{Link{Flow: FlowNone, Tag: "link.on"}, true},
		{Link{Flow: FlowForward, Tag: "link.gone"}, false},
	} {
		if got := v.live(tt.l); got != tt.want {
			t.Errorf("live(%+v) = %v, want %v", tt.l, got, tt.want)
		}
	}
}

// TestPipeStateComesFromItsTag 验 linkState 来自 tag，无 tag 则 unknown。
func TestPipeStateComesFromItsTag(t *testing.T) {
	res, _ := countingResolver(map[string]Value{
		"link.on":    {State: StateOn, Valid: true},
		"link.alarm": {State: StateAlarm, Valid: true},
		"link.fault": {State: StateFault, Valid: true},
		"link.count": {Number: 3, Valid: true},
		"link.gone":  {Valid: false},
	})
	v := newData(res, nil, 0, testNow)
	for _, tt := range []struct {
		l    Link
		want State
	}{
		{Link{Flow: FlowForward}, StateUnknown},
		{Link{Tag: "link.alarm"}, StateAlarm},
		{Link{Tag: "link.fault"}, StateFault},
		{Link{Tag: "link.count"}, StateOn},
		{Link{Tag: "link.gone"}, StateUnknown},
	} {
		if got := v.linkState(tt.l); got != tt.want {
			t.Errorf("linkState(%+v) = %v, want %v", tt.l, got, tt.want)
		}
	}
}

// TestHiddenNodesTakeTheirPipesWithThem 验隐藏节点及其连线不出现在可见集。
func TestHiddenNodesTakeTheirPipesWithThem(t *testing.T) {
	// 隐藏舞台时，连到它的管不应悬空可见。
	doc := &Doc{
		Name: "x", Width: 100, Height: 100,
		Nodes: []Node{
			{ID: "a", Box: Box{W: 10, H: 10}},
			{ID: "b", Box: Box{W: 10, H: 10}, Hidden: true},
		},
		Links: []Link{
			{From: Port{Node: "a"}, To: Port{Node: "b"}},
			{From: Port{Node: "a"}, To: Port{At: &Point{X: 5, Y: 5}}},
			{From: Port{Node: "gone"}, To: Port{Node: "a"}},
		},
	}
	if got := doc.VisibleNodes(); len(got) != 1 || got[0].ID != "a" {
		t.Errorf("visible nodes = %v", got)
	}
	if got := doc.VisibleLinks(); len(got) != 1 || got[0].To.At == nil {
		t.Errorf("visible links = %v, want only the lead to a place", got)
	}
}

// TestSummaryNamesTheWorstState 验 summary 取最差行状态或节点自身。
func TestSummaryNamesTheWorstState(t *testing.T) {
	if got := summary(StateOn, []State{StateOn, StateAlarm}); got != "alarm" {
		t.Errorf("summary = %q, want the row that needs the operator", got)
	}
	if got := summary(StateOn, []State{StateOn}); got != "on" {
		t.Errorf("summary = %q, want the node's own state", got)
	}
	if got := summary(StateUnknown, []State{StateOff}); got != "off" {
		t.Errorf("summary = %q, want a row's state when the node has none", got)
	}
	if got := summary(StateUnknown, nil); got != "unknown" {
		t.Errorf("summary = %q", got)
	}
}

// TestQualityTravelsWithItsValue 验 Quality 随 Value 经过期与展示检查保留。
func TestQualityTravelsWithItsValue(t *testing.T) {
	res, _ := countingResolver(map[string]Value{
		"forced": {Number: 4, Valid: true, Quality: QualityForced},
		"masked": {Text: "hold", Valid: true, Quality: QualityMasked},
		"guess":  {Number: 1, Valid: true, Quality: QualityUncertain, Updated: testNow},
		"stale":  {Number: 2, Valid: true, Quality: QualityGood, Updated: testNow.Add(-2 * time.Minute)},
	})
	v := newData(res, nil, time.Minute, testNow)
	if got := v.value("forced"); got.Quality != QualityForced || got.Number != 4 {
		t.Errorf("a forced value came back %+v, keeping its number and its mark", got)
	}
	if got := v.value("masked"); got.Quality != QualityMasked || got.Text != "hold" {
		t.Errorf("a masked value came back %+v", got)
	}
	if got := v.value("guess"); got.Quality != QualityUncertain {
		t.Errorf("an uncertain answer came back %+v", got)
	}
	if got := v.value("stale"); got.Quality != QualityBad || got.Valid || got.Number != 0 {
		t.Errorf("an answer that went stale still reads as a value: %+v", got)
	}
	if got := v.value("none"); got.Quality != QualityBad {
		t.Errorf("a tag nothing answers is marked as nothing: %+v", got)
	}
	for _, q := range []uint8{QualityGood, QualityUncertain} {
		if marks(q) {
			t.Errorf("quality %d is worth a badge, and it is not", q)
		}
	}
	for _, q := range []uint8{QualityBad, QualityForced, QualityMasked} {
		if !marks(q) {
			t.Errorf("quality %d should be marked and is not", q)
		}
	}
	if qualityWord(QualityGood, DefaultLabels()) != "" || qualityWord(QualityForced, DefaultLabels()) == "" {
		t.Error("which qualities have a word of their own is wrong")
	}
}

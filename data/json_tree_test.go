package data

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// payload 摊开搜索用例共用的那份 JSON：inner 只有把 outer 摊开才看得见。
func payload(t *testing.T) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(`{"outer":{"inner":"deep"},"count":2}`), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// TestJSONTreeSearchOpensHits 检查查询词把命中的分支摊开、清空又收回去。
func TestJSONTreeSearchOpensHits(t *testing.T) {
	v := payload(t)
	open := ui.NewSet[string]()
	query := "deep"
	tt := uitest.Open(t, func() { JSONTree("Payload", v, open, JSONTreeOptions{Query: &query}) }, 400, 400)
	if !open.Has("$") || !open.Has("$/outer") || !tt.HasText("inner") {
		t.Fatalf("seeded query %q: texts %q", query, tt.Texts())
	}
	settles(t, tt, "searched")
	query = ""
	tt.Advance(2 * time.Second)
	if open.Has("$") || open.Has("$/outer") || tt.HasText("inner") {
		t.Fatalf("cleared query: texts %q", tt.Texts())
	}
	settles(t, tt, "cleared")
}

// TestJSONTreeSearchKeepsHostBranch 检查收回只收本件替宿主摊开的那几条分支：
// 宿主自己开着的分支不能因为搜索框清空就被折上。
func TestJSONTreeSearchKeepsHostBranch(t *testing.T) {
	v := payload(t)
	open := ui.NewSet[string]()
	open.Add("$/outer")
	query := "deep"
	tt := uitest.Open(t, func() { JSONTree("Payload", v, open, JSONTreeOptions{Query: &query}) }, 400, 400)
	settles(t, tt, "seeded")
	query = ""
	tt.Advance(2 * time.Second)
	if !open.Has("$/outer") {
		t.Error("the search folded the host's own branch")
	}
	if open.Has("$") {
		t.Error("the search left the root it opened itself")
	}
	settles(t, tt, "cleared")
}

// TestJSONTreeSearchTyping 检查敲进过滤条的字写回宿主指针，
// 而且当场就把深层节点摊出来。
func TestJSONTreeSearchTyping(t *testing.T) {
	v := payload(t)
	open := ui.NewSet[string]()
	query := ""
	tt := uitest.Open(t, func() { JSONTree("Payload", v, open, JSONTreeOptions{Query: &query}) }, 400, 400)
	if tt.HasText("inner") {
		t.Fatal("a deep key shows with an empty query")
	}
	click(t, tt, "Search this JSON")
	tt.Type("deep")
	settles(t, tt, "typed")
	if query != "deep" {
		t.Errorf("host query %q", query)
	}
	if !open.Has("$/outer") || !tt.HasText("inner") {
		t.Errorf("typed query: texts %q", tt.Texts())
	}
}

// TestJSONTreeSearchHighlights 检查命中那几字母转了 Accent：
// 摊开只说明找得到，颜色才说明是哪一段。
func TestJSONTreeSearchHighlights(t *testing.T) {
	th := ui.LightTheme()
	v := payload(t)
	open := ui.NewSet[string]()
	query := "inne"
	tt := uitest.Open(t, func() { JSONTree("Payload", v, open, JSONTreeOptions{Query: &query}) }, 400, 400)
	settles(t, tt, "hit")
	if !tinted(tt, find(t, tt, "inner"), th.Accent) {
		t.Error("the hit is not painted in the accent color")
	}
}

package input

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestFilterSearch(t *testing.T) {
	query, selected := "", []string{}
	tt := ui.NewTester(func() {
		FilterSearch(&query, []string{"UI", "Docs"}, &selected, FilterSearchOptions{})
	}, 400, 240)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("motion")
	if query != "motion" || !appended(before, sound.Tick) {
		t.Fatalf("query %q", query)
	}
	if err := tt.Click("UI"); err != nil {
		t.Fatal(err)
	}
	if len(selected) != 1 || selected[0] != "UI" || !appended(before, sound.Toggle) {
		t.Errorf("selected %q", selected)
	}
	// 勾选现问选中镜像：把 slices.Contains(*selected, filter) 在装配那一轮抄成定值时，
	// 点完一颗 Checked 纹丝不动（探针实测），底色那条补间也被巡检报成 never run again。
	wantChecked(t, tt, "UI", true)
	wantChecked(t, tt, "Docs", false)
	// 宿主从别处换一批筛选，界面也得跟上：点不点是一回事，镜像不镜像才是根。
	selected = []string{"Docs"}
	tt.Advance(time.Second)
	wantChecked(t, tt, "UI", false)
	wantChecked(t, tt, "Docs", true)
	quiet(t, tt)
}

func TestSearchHistory(t *testing.T) {
	query, history := ui.NewSignal(""), []string{}
	tt := ui.NewTester(func() { SearchHistory(query, &history, SearchHistoryOptions{}) }, 400, 300)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("first")
	tt.Key(0, ui.KeyEnter)
	if len(history) != 1 || history[0] != "first" {
		t.Fatalf("history %q", history)
	}
	tt.Key(0, ui.KeyEnter) // the same search again, which the field must catch
	if len(history) != 1 {
		t.Fatalf("a repeated search made history %q", history)
	}
	query.Set("")
	tt.Frame()
	if err := tt.Click("Use first"); err != nil {
		t.Fatal(err)
	}
	if query.Peek() != "first" || !appended(before, sound.Select) {
		t.Errorf("query %q", query.Peek())
	}
	if err := tt.Click("Remove first"); err != nil {
		t.Fatal(err)
	}
	if len(history) != 0 || !appended(before, sound.Delete) {
		t.Errorf("history %q", history)
	}
	tt.Frame()
	if !tt.HasText("No recent searches") {
		t.Errorf("texts %q after the last search went", tt.Texts())
	}
}

func TestDebouncedSearch(t *testing.T) {
	query, reported, changed := "", "", 0
	tt := ui.NewTester(func() {
		DebouncedSearch("Search", &query, &reported, DebouncedSearchOptions{Delay: 300 * time.Millisecond}).OnChange(func() { changed++ })
	}, 400, 200)
	tt.Key(0, ui.KeyTab)
	tt.Type("query")
	if reported != "" || !tt.HasText("Searching") {
		t.Fatal("reported before the pause")
	}
	tt.Advance(300 * time.Millisecond)
	if reported != "query" || changed == 0 || tt.HasText("Searching") {
		t.Errorf("reported %q, changed %d, texts %q", reported, changed, tt.Texts())
	}
}

func TestVerifyField(t *testing.T) {
	code := ""
	tt := ui.NewTester(func() { VerifyField("Code", &code, VerifyFieldOptions{}) }, 400, 240)
	before := baseline()
	if err := tt.Click("Send code"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Resend in") || !appended(before, sound.Send) {
		t.Fatal("send did not count down")
	}
	tt.Advance(3 * time.Second)
	if !tt.HasText("Send code") {
		t.Error("resend did not re-enable")
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("1234")
	if code != "1234" {
		t.Errorf("code %q", code)
	}
}

func TestSignaturePad(t *testing.T) {
	changed := 0
	tt := ui.NewTester(func() {
		SignaturePad(SignaturePadOptions{}).OnChange(func() { changed++ })
	}, 400, 300)
	before := baseline()
	tt.Press(ui.Point{X: 20, Y: 20}, 0)
	tt.MoveTo(ui.Point{X: 80, Y: 60})
	tt.Release(ui.Point{X: 80, Y: 60})
	if changed != 1 || !appended(before, sound.Tick) {
		t.Fatalf("changed %d, cues %v", changed, sound.Recent())
	}
	if err := tt.Click("Clear signature"); err != nil {
		t.Fatal(err)
	}
	if changed != 2 || !appended(before, sound.Close) {
		t.Errorf("changed %d, cues %v", changed, sound.Recent())
	}
}

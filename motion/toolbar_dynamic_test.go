package motion

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// TestToolbarDynamicExpand checks the search tap morphs the pill into a field.
func TestToolbarDynamicExpand(t *testing.T) {
	q := ""
	tt := uitest.Open(t, func() {
		ToolbarDynamic(&q, ToolbarDynamicOptions{Placeholder: "Find notes"})
	}, 320, 60)
	tt.Frame()
	if _, ok := tt.Find("search"); !ok {
		t.Fatalf("closed pill lacks search: %q", tt.Texts())
	}
	if _, ok := tt.Find("back"); ok {
		t.Error("back button shown before expanding")
	}
	before := baseline()
	if err := tt.Click("search"); err != nil {
		t.Fatalf("search tap failed: %v", err)
	}
	for i := 0; i < 8; i++ {
		tt.Advance(60 * time.Millisecond)
		tt.Frame()
	}
	if _, ok := tt.Find("back"); !ok {
		t.Errorf("expanded pill lacks back: %q", tt.Texts())
	}
	cues(t, before, sound.Open)
	before = baseline()
	if err := tt.Click("back"); err != nil {
		t.Fatalf("back tap failed: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("search"); !ok {
		t.Errorf("pill did not collapse back: %q", tt.Texts())
	}
	cues(t, before, sound.Close)
	quiet(t, tt)

}

// TestToolbarDynamicControlledOpen checks a host-owned Open drives the state.
func TestToolbarDynamicControlledOpen(t *testing.T) {
	open := true
	tt := uitest.Open(t, func() {
		ToolbarDynamic(nil, ToolbarDynamicOptions{Open: &open})
	}, 320, 60)
	tt.Frame()
	if _, ok := tt.Find("back"); !ok {
		t.Fatalf("host-open pill lacks a back button: %q", tt.Texts())
	}
	tt.Click("back")
	tt.Frame()
	if open {
		t.Error("back tap did not clear the host Open flag")
	}
	quiet(t, tt)

}

// TestToolbarDynamicHostQuery 查宿主在挂载之后写的查询词进不进得了框：视图只装配一轮，
// 桥不回头读指针的话，输入框读到的还是装配那一刻的空串。
func TestToolbarDynamicHostQuery(t *testing.T) {
	q := ""
	open := true
	tt := uitest.Open(t, func() {
		ToolbarDynamic(&q, ToolbarDynamicOptions{Open: &open, Placeholder: "Find notes"})
	}, 320, 60)
	tt.Frame()
	q = "drift"
	hostTick(tt)
	field, ok := tt.AccessByRole(ui.RoleTextField, "")
	if !ok {
		t.Fatalf("the expanded pill draws no text field: %q", tt.Texts())
	}
	if field.Value != "drift" {
		t.Errorf("field reads %q after the host wrote the query", field.Value)
	}
	quiet(t, tt)
}

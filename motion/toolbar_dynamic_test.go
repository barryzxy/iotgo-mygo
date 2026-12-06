package motion

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// TestToolbarDynamicExpand checks the search tap morphs the pill into a field.
func TestToolbarDynamicExpand(t *testing.T) {
	q := ""
	tt := ui.NewTester(func(c *ui.Context) {
		ToolbarDynamic(c, &q, ToolbarDynamicOptions{Placeholder: "Find notes"})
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
}

// TestToolbarDynamicControlledOpen checks a host-owned Open drives the state.
func TestToolbarDynamicControlledOpen(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		ToolbarDynamic(c, nil, ToolbarDynamicOptions{Open: &open})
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
}

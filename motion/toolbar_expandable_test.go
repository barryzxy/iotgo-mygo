package motion

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// toolbarItems builds two glyph items whose drawer text is distinct.
func toolbarItems() []ToolbarItem {
	return []ToolbarItem{
		{ID: "a", Label: "one", Glyph: "1", Content: func() {}},
		{ID: "b", Label: "two", Glyph: "2", Content: func() {}},
	}
}

// TestToolbarExpandableToggle checks a tap opens the drawer and a second closes it.
func TestToolbarExpandableToggle(t *testing.T) {
	active := -1
	tt := uitest.Open(t, func() {
		its := []ToolbarItem{
			{ID: "a", Label: "one", Glyph: "1", Content: func() { ui.Text("drawer-one") }},
			{ID: "b", Label: "two", Glyph: "2", Content: func() { ui.Text("drawer-two") }},
		}
		ToolbarExpandable(its, &active, ToolbarExpandableOptions{})
	}, 320, 260)
	tt.Frame()
	if tt.HasText("drawer-one") {
		t.Fatal("drawer open before any tap")
	}
	if err := tt.Click("one"); err != nil {
		t.Fatalf("no clickable button: %q (%v)", tt.Texts(), err)
	}
	for i := 0; i < 8; i++ {
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
	}
	if active != 0 {
		t.Errorf("active = %d, want 0", active)
	}
	if !tt.HasText("drawer-one") {
		t.Errorf("drawer content missing: %q", tt.Texts())
	}
	if err := tt.Click("one"); err != nil {
		t.Fatalf("reopen tap failed: %v", err)
	}
	for i := 0; i < 12; i++ {
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
	}
	if active != -1 {
		t.Errorf("second tap left active = %d, want -1", active)
	}
	quiet(t, tt)

}

// TestToolbarExpandableNilActive checks a nil selection still renders the bar.
func TestToolbarExpandableNilActive(t *testing.T) {
	tt := uitest.Open(t, func() {
		ToolbarExpandable(toolbarItems(), nil, ToolbarExpandableOptions{Width: 200, PanelHeight: 60})
	}, 240, 120)
	tt.Frame()
	if !tt.HasText("1") || !tt.HasText("2") {
		t.Errorf("glyph buttons missing: %q", tt.Texts())
	}
	quiet(t, tt)

}

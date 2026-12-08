package shell

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestZZProbe(t *testing.T) {
	f, _ := fixture(SidebarOptions{ShowToggle: true, ToggleLabel: "Fold"})
	tt := ui.NewTester(f.view, 820, 600)
	r, _ := tt.Find("Fold")
	t.Logf("Fold rect=%v center=%v", r, r.Center())
	tt.ClickAt(r.Center())
	tt.Frame()
	t.Logf("after ClickAt fold open=%v", f.SideExpanded())
	r2, _ := tt.Find("Minimize")
	t.Logf("Minimize rect=%v", r2)
	tt.ClickAt(r2.Center())
	tt.Frame()
	t.Logf("cursor at fold center = %v", tt.Cursor())
	tt.MoveTo(r.Center())
	t.Logf("cursor after move = %v", tt.Cursor())
}

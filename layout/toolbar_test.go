package layout

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestToolbarBuildsAndClicks(t *testing.T) {
	share := 0
	tt := uitest.Open(t, func() {
		Toolbar(func() {
			ui.Button("Bold")
			ui.Spacer()
			ui.Button("Share").OnClick(func() {
				share++
			})
		}).Label("Format")
	}, 400, 80)
	tt.Frame()
	// The bar exposes itself as a named toolbar and keeps its controls reachable.
	find(t, tt, "Bold")
	r := find(t, tt, "Share")
	tt.ClickAt(point(r.X+r.W/2, r.Y+r.H/2))
	tt.Frame()
	if share != 1 {
		t.Fatalf("Share clicks %d, want 1", share)
	}
	quiet(t, tt)
}

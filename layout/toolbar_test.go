package layout

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestToolbarBuildsAndClicks(t *testing.T) {
	share := 0
	tt := ui.NewTester(func() {
		Toolbar(func() {
			ui.Button("Bold")
			ui.Spacer()
			// TODO(mygo 1.0): this handler changes share, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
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

package layout

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestScrollBothTracksBothAxes(t *testing.T) {
	// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
	var st ui.ScrollState
	tt := ui.NewTester(func() {
		ScrollBoth(ScrollBothOptions{State: &st}, func() {
			ui.Box().Size(900, 700)
		}).Size(200, 160)
	}, 200, 160)
	tt.Advance(time2s)
	if st.MaxX <= 0 || st.MaxY <= 0 {
		t.Fatalf("maxX %v maxY %v, want both axes scrollable", st.MaxX, st.MaxY)
	}
	left, right := lum(tt.Image(), 1, 80), lum(tt.Image(), 198, 80)
	top, bottom := lum(tt.Image(), 100, 1), lum(tt.Image(), 100, 158)
	if right >= left || bottom >= top {
		t.Errorf("no edge shadows: left %v right %v top %v bottom %v", left, right, top, bottom)
	}
	for range 8 {
		tt.Scroll(100, 80, 400, 400)
		tt.Advance(time.Second)
	}
	if st.X < st.MaxX-1 || st.Y < st.MaxY-1 {
		t.Errorf("offsets %v %v, want both at the end %v %v", st.X, st.Y, st.MaxX, st.MaxY)
	}
	left, right = lum(tt.Image(), 1, 80), lum(tt.Image(), 198, 80)
	top, bottom = lum(tt.Image(), 100, 1), lum(tt.Image(), 100, 158)
	if left >= right || top >= bottom {
		t.Errorf("shadows did not swap ends: left %v right %v top %v bottom %v", left, right, top, bottom)
	}
}

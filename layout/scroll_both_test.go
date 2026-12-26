package layout

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestScrollBothTracksBothAxes(t *testing.T) {
	st := ui.NewScrollState()
	tt := uitest.Open(t, func() {
		ScrollBoth(ScrollBothOptions{State: st}, func() {
			ui.Box().Style(s.Width(900), s.Height(700))
		}).Style(s.Width(200), s.Height(160))
	}, 200, 160)
	tt.Advance(time2s)
	if st.MaxX() <= 0 || st.MaxY() <= 0 {
		t.Fatalf("maxX %v maxY %v, want both axes scrollable", st.MaxX(), st.MaxY())
	}
	left, right := lum(tt.Image(), 1, 80), lum(tt.Image(), 198, 80)
	top, bottom := lum(tt.Image(), 100, 1), lum(tt.Image(), 100, 158)
	if right >= left || bottom >= top {
		t.Errorf("no edge shadows: left %v right %v top %v bottom %v", left, right, top, bottom)
	}
	for range 8 {
		tt.Scroll(ui.Point{X: 100, Y: 80}, 400, 400)
		tt.Advance(time.Second)
	}
	if st.X() < st.MaxX()-1 || st.Y() < st.MaxY()-1 {
		t.Errorf("offsets %v %v, want both at the end %v %v", st.X(), st.Y(), st.MaxX(), st.MaxY())
	}
	left, right = lum(tt.Image(), 1, 80), lum(tt.Image(), 198, 80)
	top, bottom = lum(tt.Image(), 100, 1), lum(tt.Image(), 100, 158)
	if left >= right || top >= bottom {
		t.Errorf("shadows did not swap ends: left %v right %v top %v bottom %v", left, right, top, bottom)
	}
	quiet(t, tt)
}

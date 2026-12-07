package feedback

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestLoadingVeilSkeleton(t *testing.T) {
	loading := true
	tt := ui.NewTester(func() {
		LoadingVeil(loading, LoadingVeilOptions{Lines: 3, Avatar: true}, func() { ui.Text("Report").Style(s.Padding(40)) })
	}, 400, 300)
	if tt.HasText("Report") || tt.HasText("Loading") {
		t.Fatalf("skeleton veil shows %q", tt.Texts())
	}
	loops(t, tt, "skeleton sheen")
	loading = false
	tt.Frame()
	settles(t, tt, "skeleton to content")
	if !tt.HasText("Report") {
		t.Errorf("content stayed hidden: %q", tt.Texts())
	}
}

func TestToasterPlacement(t *testing.T) {
	added, place := false, ToastPlacement(0)
	tt := ui.NewTester(func() {
		c := ui.Current()
		if !added {
			added = true
			c.AddToast(ui.Toast{ID: "a", Title: "Hello", Timeout: -1})
		}
		Toaster(ToasterOptions{Placement: place})
	}, 500, 300)
	tt.Advance(time.Second)
	low := find(t, tt, "Hello")
	place = ToastTop | ToastLeft
	tt.Frame()
	tt.Advance(time.Second)
	high := find(t, tt, "Hello")
	if high.Y >= low.Y || high.X >= low.X {
		t.Errorf("top left %v stayed from bottom right %v", high, low)
	}
}

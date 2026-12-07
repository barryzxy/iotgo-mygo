package feedback

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestLoadingVeilSkeleton(t *testing.T) {
	loading := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		LoadingVeil(loading.Get, LoadingVeilOptions{Lines: 3, Avatar: true}, func() { ui.Text("Report").Style(s.Padding(40)) })
	}, 400, 300)
	if tt.HasText("Report") || tt.HasText("Loading") {
		t.Fatalf("skeleton veil shows %q", tt.Texts())
	}
	loops(t, tt, "skeleton sheen")
	loading.Set(false)
	tt.Frame()
	settles(t, tt, "skeleton to content")
	if !tt.HasText("Report") {
		t.Errorf("content stayed hidden: %q", tt.Texts())
	}
}

func TestToasterPlacement(t *testing.T) {
	added := ui.NewSignal(false)
	place := ui.NewSignal(ToastBottom | ToastRight)
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Watch(added.Get, func(bool, bool) {
			if !added.Get() {
				return
			}
			c.AddToast(ui.Toast{ID: "a", Title: "Hello", Timeout: -1})
		})
		Toaster(ToasterOptions{Placement: place.Get})
	}, 500, 300)
	added.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	low := find(t, tt, "Hello")
	place.Set(ToastTop | ToastLeft)
	tt.Frame()
	tt.Advance(time.Second)
	high := find(t, tt, "Hello")
	if high.X >= low.X {
		t.Errorf("top left %v stayed from bottom right %v on X", high, low)
	}
}

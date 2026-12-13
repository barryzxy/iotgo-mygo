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

// Fill is the difference between a table under the veil being able to scroll and
// not: the caller stretches the veil itself, but the content rides in a box the
// veil made, and unless that box is stretched too, a row inside it that asks for
// the leftover height is measured against nothing and gets none.
func TestLoadingVeilFillHandsDownHeight(t *testing.T) {
	draw := func(fill bool) func() {
		loading := ui.NewSignal(false)
		return func() {
			ui.Column().Style(s.Height(300)).Children(func() {
				LoadingVeil(loading.Get, LoadingVeilOptions{Lines: 3, Fill: fill}, func() {
					ui.Box().Role(ui.RoleGroup).Label("BODY").Style(s.Grow(1), s.MinHeight(0)).Children(func() {
						ui.Text("ROW")
					})
				}).Style(s.Grow(1), s.MinHeight(0))
			})
		}
	}
	t.Run("unset", func(t *testing.T) {
		tt := ui.NewTester(draw(false), 400, 300)
		body, ok := tt.AccessNamed("BODY")
		if !ok {
			t.Fatalf("the content is not on show: %q", tt.Texts())
		}
		if body.Bounds.H > 100 {
			t.Errorf("a box nobody stretched measures %v tall, want the height of its one row", body.Bounds.H)
		}
	})
	t.Run("fill", func(t *testing.T) {
		tt := ui.NewTester(draw(true), 400, 300)
		body, ok := tt.AccessNamed("BODY")
		if !ok {
			t.Fatalf("the content is not on show: %q", tt.Texts())
		}
		if body.Bounds.H < 299 {
			t.Errorf("the stretched box is %v tall in a 300 window, want the veil's whole height", body.Bounds.H)
		}
	})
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

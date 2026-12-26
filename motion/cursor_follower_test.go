package motion

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// badgeStage returns a builder whose badge paints a labelled 16px accent box so
// a test can locate it with Find while moving the pointer.
func badgeStage(o CursorFollowerOptions) {
	CursorFollower(nil, func() {
		ui.Box().Style(s.Width(16), s.Height(16), s.Background(s.Palette.Accent)).Label("badge")
	}, o)
}

func TestCursorFollower(t *testing.T) {
	// A short stage so a pointer at y=160 is clearly outside its hover area.
	build := func() { badgeStage(CursorFollowerOptions{Height: 80}) }
	tt := uitest.Open(t, build, 300, 200)
	tt.Frame()
	if _, ok := tt.Find("badge"); ok {
		t.Error("badge drawn before any hover")
	}
	// Enter the stage: the badge should fade in and trail the pointer.
	tt.MoveTo(ui.Point{X: 150, Y: 40})
	tt.Frame()
	settles(t, tt, "badge in")
	r, ok := tt.Find("badge")
	if !ok {
		t.Fatal("badge never appeared on hover")
	}
	if r.X < 150 || r.X > 190 || r.Y < 40 || r.Y > 70 {
		t.Errorf("badge at %v,%v, want it trailing the 150,40 pointer", r.X, r.Y)
	}
	// Leave the stage: the badge fades out and is dropped entirely.
	tt.MoveTo(ui.Point{X: 150, Y: 160})
	tt.Frame()
	settles(t, tt, "badge out")
	if _, ok := tt.Find("badge"); ok {
		t.Error("badge outstayed the hover")
	}
	quiet(t, tt)

}

func TestCursorFollowerReduceMotion(t *testing.T) {
	tt := uitest.Open(t, func() { badgeStage(CursorFollowerOptions{}) }, 300, 200)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.MoveTo(ui.Point{X: 120, Y: 24})
	tt.Frame()
	// With less motion the badge shows at once, no trailing settle needed.
	if _, ok := tt.Find("badge"); !ok {
		t.Error("still mode hid the badge on hover")
	}
	if tt.FrameRequested() {
		t.Error("still mode kept animating the follow")
	}
	panics(t, "no badge", func() {
		render(func() { CursorFollower(nil, nil, CursorFollowerOptions{}) })
	})
	quiet(t, tt)

}

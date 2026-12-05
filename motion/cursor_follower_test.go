package motion

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// badgeStage returns a builder whose badge paints a labelled 16px accent box so
// a test can locate it with Find while moving the pointer.
func badgeStage(c *ui.Context, o CursorFollowerOptions) {
	CursorFollower(c, nil, func() {
		ui.Box(c).Size(16, 16).Background(c.Theme().Accent).Label("badge")
	}, o)
}

func TestCursorFollower(t *testing.T) {
	// A short stage so a pointer at y=160 is clearly outside its hover area.
	build := func(c *ui.Context) { badgeStage(c, CursorFollowerOptions{Height: 80}) }
	tt := ui.NewTester(build, 300, 200)
	tt.Frame()
	if _, ok := tt.Find("badge"); ok {
		t.Error("badge drawn before any hover")
	}
	// Enter the stage: the badge should fade in and trail the pointer.
	tt.Move(150, 40)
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
	tt.Move(150, 160)
	tt.Frame()
	settles(t, tt, "badge out")
	if _, ok := tt.Find("badge"); ok {
		t.Error("badge outstayed the hover")
	}
}

func TestCursorFollowerReduceMotion(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) { badgeStage(c, CursorFollowerOptions{}) }, 300, 200)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Move(120, 24)
	tt.Frame()
	// With less motion the badge shows at once, no trailing settle needed.
	if _, ok := tt.Find("badge"); !ok {
		t.Error("still mode hid the badge on hover")
	}
	if tt.FramePending() {
		t.Error("still mode kept animating the follow")
	}
	panics(t, "no badge", func() {
		render(func(c *ui.Context) { CursorFollower(c, nil, nil, CursorFollowerOptions{}) })
	})
}

package button

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFaceKeepsItsOwnCrossSize(t *testing.T) {
	ttCol := uitest.Open(t, func() {
		ui.Column().Style(s.Width(360), s.Gap(8)).Children(func() {
			Button("Continue", ButtonOptions{})
		})
	}, 420, 200)
	ttCol.Frame()
	face := find(t, ttCol, "Continue")
	hostW := float32(360)
	if face.W >= hostW-20 {
		t.Errorf("a plain button widened to %v of the column's %v", face.W, hostW)
	}

	ttRow := uitest.Open(t, func() {
		ui.Row().Style(s.Height(120), s.Gap(8)).Children(func() {
			Button("Continue", ButtonOptions{})
		})
	}, 420, 200)
	ttRow.Frame()
	inRow := find(t, ttRow, "Continue")
	if inRow.H >= 100 {
		t.Errorf("a button in a row grew to %v of the row's 120", inRow.H)
	}
	if inRow.W < face.W-0.5 || inRow.W > face.W+0.5 {
		t.Errorf("the same label measured %v wide in a row, %v in a column", inRow.W, face.W)
	}
	quiet(t, ttCol)
	quiet(t, ttRow)
}

func TestHostAlignSelfOutvotesTheFace(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Width(360), s.Gap(8), s.Align(s.Center)).Children(func() {
			Button("Plain", ButtonOptions{})
			Button("Centered", ButtonOptions{}).Style(s.AlignSelf(s.Center))
			Button("Full", ButtonOptions{Full: true})
		})
	}, 420, 240)
	tt.Frame()
	plain := find(t, tt, "Plain")
	told := find(t, tt, "Centered")
	full := find(t, tt, "Full")
	hostX := plain.X
	if plain.X > hostX+0.5 {
		t.Errorf("a centered host moved the face to x %v from %v", plain.X, hostX)
	}
	if told.X <= hostX+20 {
		t.Errorf("the host's AlignSelf(Center) left the face at x %v of %v", told.X, hostX)
	}
	if full.W < 360-0.5 {
		t.Errorf("Full reached %v, not the column's 360", full.W)
	}
	quiet(t, tt)
}

func TestClaimedCenterStillYieldsToTheHost(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Width(360), s.Gap(8)).Children(func() {
			ui.Column().Label("claimed").Style(s.Width(200), s.AlignSelf(s.Center))
			ui.Column().Label("start").Style(s.Width(200), s.AlignSelf(s.Start))
		})
	}, 420, 240)
	tt.Frame()
	claimed, _ := tt.Find("claimed")
	start, _ := tt.Find("start")
	hostX := start.X
	if claimed.X <= hostX+20 {
		t.Errorf("a claimed center sat at x %v of %v", claimed.X, hostX)
	}
	if start.X > hostX+0.5 {
		t.Errorf("the host's AlignSelf(Start) left the block at x %v", start.X)
	}
	quiet(t, tt)
}

func TestFaceStaysTheHostsChild(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Row().Style(s.Width(360), s.Height(60)).Children(func() {
			Button("Grow btn", ButtonOptions{}).Style(s.Grow(1), s.MinWidth(0))
		})
	}, 420, 200)
	tt.Frame()
	face := find(t, tt, "Grow btn")
	rowW := float32(360)
	if face.W < rowW-0.5 {
		t.Errorf("Grow(1) reached %v of the row's %v", face.W, rowW)
	}
	if face.H >= 60-0.5 {
		t.Errorf("the row's Grow also stretched the face to %v of 60", face.H)
	}
	quiet(t, tt)
}

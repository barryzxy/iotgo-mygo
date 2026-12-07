package button

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestFaceKeepsItsOwnCrossSize checks the face does not stretch where MyGo would
// have it: a container that never named AlignItems resolves alignAuto to Stretch,
// so the AlignSelf(Start) the parts claim is what keeps a button a button in a
// plain column and its height in a plain row. Drop that claim and every toolbar's
// face fills the line.
func TestFaceKeepsItsOwnCrossSize(t *testing.T) {
	var face, host, inRow ui.Rect
	tt := ui.NewTester(func() {
		col := ui.Column().Style(s.Width(360), s.Gap(8))
		col.Children(func() {
			b := Button("Continue", ButtonOptions{})
			face, host = b.LayoutBounds(), col.LayoutBounds()
		})
		row := ui.Row().Style(s.Height(120), s.Gap(8))
		row.Children(func() {
			inRow = Button("Continue", ButtonOptions{}).LayoutBounds()
		})
	}, 420, 320)
	tt.Frame()
	tt.Frame()
	if face.W >= host.W-20 {
		t.Errorf("a plain button widened to %v of the column's %v: the face no longer keeps its content size", face.W, host.W)
	}
	if inRow.H >= 100 {
		t.Errorf("a button in a row grew to %v of the row's 120: the face let the line stretch it", inRow.H)
	}
	if inRow.W < face.W-0.5 || inRow.W > face.W+0.5 {
		t.Errorf("the same label measured %v wide in a row, %v in a column", inRow.W, face.W)
	}
}

// TestHostAlignSelfOutvotesTheFace holds the host's half of the placement deal. A
// host's AlignItems cannot move a claimed face - that is MyGo's order, AlignSelf
// overrides it. So centering a button means saying so on the element handed
// back. Remove the claim, or hide the face in a placer, and that bound lands
// back on the start edge.
func TestHostAlignSelfOutvotesTheFace(t *testing.T) {
	var host, plain, told, full ui.Rect
	tt := ui.NewTester(func() {
		col := ui.Column().Style(s.Width(360), s.Gap(8), s.Align(s.Center))
		col.Children(func() {
			plain = Button("Plain", ButtonOptions{}).LayoutBounds()
			told = Button("Plain", ButtonOptions{}).Style(s.AlignSelf(s.Center)).LayoutBounds()
			full = Button("Full", ButtonOptions{Full: true}).LayoutBounds()
			host = col.LayoutBounds()
		})
	}, 420, 240)
	tt.Frame()
	tt.Frame()
	if plain.X > host.X+0.5 {
		t.Errorf("a centered host moved the face to x %v from %v: the face is meant to keep its own size until the host says otherwise", plain.X, host.X)
	}
	if told.X <= host.X+20 {
		t.Errorf("the host's AlignSelf(Center) left the face at x %v of %v: a claim the host cannot outvote is the host having no say", told.X, host.X)
	}
	if full.W < host.W-0.5 {
		t.Errorf("Full reached %v, not the column's %v", full.W, host.W)
	}
}

// TestClaimedCenterStillYieldsToTheHost holds the half of the deal that lets a
// component pick a default place: MyGo writes align into one field, so the last
// AlignSelf wins. Measured, x 80 became x 0, which is why a claimed center is
// allowed. A Full face kept 360 wide under AlignSelf(Start), so filling stays
// the host's to ask for.
func TestClaimedCenterStillYieldsToTheHost(t *testing.T) {
	var host, claimed, told ui.Rect
	tt := ui.NewTester(func() {
		col := ui.Column().Style(s.Width(360), s.Gap(8))
		col.Children(func() {
			claimed = ui.Column().Style(s.Width(200), s.AlignSelf(s.Center)).LayoutBounds()
			told = ui.Column().Style(s.Width(200), s.AlignSelf(s.Start)).LayoutBounds()
			host = col.LayoutBounds()
		})
	}, 420, 240)
	tt.Frame()
	tt.Frame()
	if claimed.X <= host.X+20 {
		t.Errorf("a claimed center sat at x %v of %v: the claim is not reaching the layout", claimed.X, host.X)
	}
	if told.X > host.X+0.5 {
		t.Errorf("the host's AlignSelf(Start) left the block at x %v: a claim the host cannot take back is the host having no say", told.X)
	}
}

// TestFaceStaysTheHostsChild keeps the face itself in the host's line. Wrapping it
// in a placer of the library's own would answer the host's AlignItems neatly and
// steal the host's Grow at the same time: chained on the returned element it would
// fall inside the placer, across the wrong axis. This is the test that says so.
func TestFaceStaysTheHostsChild(t *testing.T) {
	var face, row ui.Rect
	tt := ui.NewTester(func() {
		r := ui.Row().Style(s.Width(360), s.Height(60))
		r.Children(func() {
			b := Button("Continue", ButtonOptions{}).Style(s.Grow(1), s.MinWidth(0))
			face, row = b.LayoutBounds(), r.LayoutBounds()
		})
	}, 420, 200)
	tt.Frame()
	tt.Frame()
	if face.W < row.W-0.5 {
		t.Errorf("Grow(1) reached %v of the row's %v: the face is no longer the child the host lays out", face.W, row.W)
	}
	if face.H >= row.H-0.5 {
		t.Errorf("the row's Grow also stretched the face to %v of %v: it grew across the axis", face.H, row.H)
	}
}

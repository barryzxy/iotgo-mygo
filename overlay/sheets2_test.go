package overlay

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// pull drags from a point in frame steps, then releases.
func pull(tt *ui.Tester, x, y, dx, dy float32, steps int) {
	tt.Press(ui.Point{X: x, Y: y}, 0)
	for i := 1; i <= steps; i++ {
		tt.MoveTo(ui.Point{X: x + dx*float32(i)/float32(steps), Y: y + dy*float32(i)/float32(steps)})
		tt.Advance(16 * time.Millisecond)
	}
	tt.Release(ui.Point{X: x + dx, Y: y + dy})
	tt.Frame()
}

func TestShareSheet(t *testing.T) {
	targets := []ShareTarget{{"Mail", "mail"}, {"Messages", "message-circle"}}
	chosen, open, changed := -1, true, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		ShareSheet("Share", "https://crychic.dev/a", targets, &chosen, &open, ShareSheetOptions{}).OnChange(func() { changed++ })
	}, 500, 500)
	settles(t, tt, "sheet")
	before := baseline()
	click(t, tt, "Copy link")
	tt.Frame()
	if tt.Clipboard() != "https://crychic.dev/a" || !tt.HasText("Copied") || changed != 1 {
		t.Fatalf("copy: clipboard %q, changed %d, %q", tt.Clipboard(), changed, tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if tt.HasText("Copied") {
		t.Error("Copied stayed")
	}
	click(t, tt, "Messages")
	if chosen != 1 || open || changed != 2 {
		t.Errorf("share: chosen %d, open %v, changed %d", chosen, open, changed)
	}
	cues(t, before, sound.Pop, sound.Pop)
	panics(t, "no link", func() {
		render(func() { ch, o := -1, true; ShareSheet("x", "", targets, &ch, &o, ShareSheetOptions{}) })
	})
}

func TestActionSheet(t *testing.T) {
	actions := []MenuItem{{"Archive", "archive", "", "", false}, {"Delete", "trash-2", "", "", false}}
	chosen, open := -1, true
	tt := ui.NewTester(func() {
		ActionSheet("Message", actions, &chosen, &open, ActionSheetOptions{})
	}, 500, 500)
	settles(t, tt, "sheet")
	before := baseline()
	click(t, tt, "Delete")
	if chosen != 1 || open {
		t.Fatalf("pick: chosen %d, open %v", chosen, open)
	}
	open = true
	tt.Frame()
	settles(t, tt, "reopened")
	click(t, tt, "Cancel")
	if chosen != 1 || open {
		t.Errorf("cancel: chosen %d, open %v", chosen, open)
	}
	cues(t, before, sound.Select, sound.Close)
}

func TestMiniPlayer(t *testing.T) {
	th := ui.LightTheme()
	playing, changed := false, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		MiniPlayer("Song", "Band", &playing, 0.5, MiniPlayerOptions{}).OnChange(func() { changed++ })
	}, 400, 200)
	if !tt.FrameRequested() {
		t.Fatal("no slide up")
	}
	settles(t, tt, "player")
	r := find(t, tt, "Song")
	// The bar sits on the bottom border's row above.
	lit, y := 0, int(r.Y+r.H)-2
	for x := int(r.X) + 8; x < int(r.X+r.W)-8; x++ {
		if p := tt.Image().RGBAAt(x, y); p.R == th.Accent.R && p.G == th.Accent.G && p.B == th.Accent.B {
			lit++
		}
	}
	if w := int(r.W) - 16; lit < w*4/10 || lit > w*6/10 {
		t.Errorf("progress lit %d of %d px, want half", lit, w)
	}
	before := baseline()
	click(t, tt, "Play")
	click(t, tt, "Pause")
	if playing || changed != 2 {
		t.Errorf("toggle twice: playing %v, changed %d", playing, changed)
	}
	cues(t, before, sound.Toggle, sound.Toggle)
	panics(t, "progress 2", func() { render(func() { p := false; MiniPlayer("x", "", &p, 2, MiniPlayerOptions{}) }) })
}

func TestFloatingPanel(t *testing.T) {
	at, changed := ui.Point{}, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		FloatingPanel("Tools", &at, FloatingPanelOptions{Height: 300}, func() { ui.Text("Brush") }).OnChange(func() { changed++ })
	}, 400, 300)
	settles(t, tt, "panel")
	r := find(t, tt, "Brush")
	before := baseline()
	pull(tt, r.X+4, r.Y+4, 100, 50, 10)
	settles(t, tt, "moved")
	if at.X < 98 || at.X > 102 || at.Y < 48 || at.Y > 52 || changed != 1 {
		t.Fatalf("drag: at %+v, changed %d", at, changed)
	}
	pull(tt, r.X+104, r.Y+54, 600, 0, 10)
	settles(t, tt, "sprung back")
	if edge := 400 - ui.LightTheme().Space(60); at.X < edge-1 || at.X > edge+1 {
		t.Errorf("past the edge: at %+v, want x %v", at, edge)
	}
	cues(t, before, sound.Drop, sound.Drop)
}

func TestPiPBox(t *testing.T) {
	corner, changed := 0, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		PiPBox("Call", &corner, PiPBoxOptions{Height: 300}, func() { ui.Text("Ada") }).OnChange(func() { changed++ })
	}, 400, 300)
	settles(t, tt, "box")
	before := baseline()
	pull(tt, 92, 60, 200, 170, 10)
	settles(t, tt, "thrown")
	if corner != 3 || changed != 1 {
		t.Fatalf("drag to bottom right: corner %d, changed %d", corner, changed)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if corner != 2 {
		t.Errorf("Left: corner %d", corner)
	}
	cues(t, before, sound.Drop, sound.Drop)
	panics(t, "corner 4", func() { render(func() { k := 4; PiPBox("x", &k, PiPBoxOptions{}, func() {}) }) })
}

func TestSheetStack(t *testing.T) {
	titles := []string{"Settings", "Account", "Password"}
	depth, changed := 0, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		SheetStack(titles, &depth, func(i int) {
			ui.Text(titles[i] + " body")
			btn := ui.ButtonBase().Label("Deeper "+titles[i]).Style(style.Width(120), style.Height(32))
			btn.OnClick(func() { depth++ })
		}, SheetStackOptions{}).OnChange(func() { changed++ })
	}, 500, 600)
	before := baseline()
	depth = 1
	tt.Frame()
	settles(t, tt, "first sheet")
	click(t, tt, "Deeper Settings")
	if depth != 2 || !tt.FrameRequested() {
		t.Fatalf("push: depth %d, moving %v", depth, tt.FrameRequested())
	}
	settles(t, tt, "second sheet")
	if !tt.HasText("Account body") {
		t.Fatalf("second sheet %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if depth != 1 || changed != 1 {
		t.Fatalf("Escape: depth %d, changed %d", depth, changed)
	}
	settles(t, tt, "popped")
	click(t, tt, "Close")
	if depth != 0 || changed != 2 {
		t.Errorf("close: depth %d, changed %d", depth, changed)
	}
	cues(t, before, sound.Open, sound.Open, sound.Close, sound.Close)
	panics(t, "too deep", func() {
		render(func() { d := 4; SheetStack(titles, &d, func(int) {}, SheetStackOptions{}) })
	})
}

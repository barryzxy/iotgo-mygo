package motion

import (
	"fmt"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

// drag presses, then moves by dx, dy in eight steps.
func drag(tt *ui.Tester, x, y, dx, dy float32) {
	tt.PressButton(pt(x, y), 0, 1)
	for i := 1; i <= 8; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.MoveTo(pt(x+dx*float32(i)/8, y+dy*float32(i)/8))
	}
	tt.ReleaseButton(pt(x+dx, y+dy), 0)
}

// spot is the mean position of pixels exactly k.
func spot(tt *ui.Tester, k style.Color) (float32, float32) {
	img, n := tt.Image(), float32(0)
	var sx, sy float32
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if p := img.RGBAAt(x, y); p.R == k.R && p.G == k.G && p.B == k.B {
				sx, sy, n = sx+float32(x), sy+float32(y), n+1
			}
		}
	}
	return sx / max(n, 1), sy / max(n, 1)
}

func TestCardStack(t *testing.T) {
	top := ui.NewSignal(0)
	tt := uitest.Open(t, padded(func() {
		CardStack(3, top, func(i int) {
			ui.Box().Style(style.Width(160), style.Height(80))
		}, CardStackOptions{})
	}), 400, 300)
	r := find(t, tt, "Card 0")
	drag(tt, r.X+80, r.Y+40, 20, 0)
	tt.Advance(2 * time.Second)
	if top.Get() != 0 {
		t.Fatal("a short drag dismissed the card")
	}
	before := baseline()
	drag(tt, r.X+80, r.Y+40, 220, 0)
	tt.Advance(2 * time.Second)
	if top.Get() != 1 {
		t.Fatalf("top %d", top.Get())
	}
	cues(t, before, sound.Swipe)
	find(t, tt, "Card 1")
	top.Set(3)
	tt.Advance(32 * time.Millisecond)
	if top.Get() != 3 {
		t.Fatalf("top stuck at %d", top.Get())
	}
	find(t, tt, "No more cards")
	quiet(t, tt)

}

func TestSwipeActions(t *testing.T) {
	chosen := -1
	tt := uitest.Open(t, padded(func() {
		SwipeActions([]string{"Archive", "Delete"}, &chosen, func() {
			ui.Box().Style(style.Width(300), style.Height(48), style.Background(style.Palette.Accent))
		})
	}), 400, 200)
	th := ui.LightTheme()
	r := find(t, tt, "row")
	// Poses skip Find; the row's right end shows the drag.
	covered := func() bool { return tinted(tt, int(r.X+290), int(r.Y+24), th.Accent) }
	before := baseline()
	drag(tt, r.X+250, r.Y+24, -200, 0)
	tt.Advance(2 * time.Second)
	if covered() {
		t.Fatal("row did not open")
	}
	cues(t, before, sound.Swipe)
	click(t, tt, "Delete")
	tt.Advance(2 * time.Second)
	if chosen != 1 || !covered() {
		t.Errorf("chosen %d, closed %v", chosen, covered())
	}
	cues(t, before, sound.Swipe, sound.Tap)
	quiet(t, tt)

}

func TestThrowable(t *testing.T) {
	slot := ui.NewSignal(0)
	tt := uitest.Open(t, padded(func() {
		Throwable("Tile", slot, ThrowableOptions{})
	}), 400, 200)
	r := find(t, tt, "Tile")
	before := baseline()
	drag(tt, r.X+30, r.Y+30, 150, 0)
	tt.Advance(2 * time.Second)
	if slot.Get() != 2 {
		t.Fatalf("slot %d", slot.Get())
	}
	cues(t, before, sound.Drop)
	tt.Key(0, ui.KeyLeft)
	tt.Advance(2 * time.Second)
	if slot.Get() != 1 {
		t.Errorf("left arrow left slot %d", slot.Get())
	}
	slot.Set(0)
	tt.Frame()
	tt.Advance(2 * time.Second)
	cues(t, before, sound.Drop, sound.Drop)
	if !tinted(tt, int(r.X+4), int(r.Y+4), ui.LightTheme().Accent) {
		t.Error("app slot 0 did not bring the tile back")
	}
	panics(t, "slot past slots", func() {
		render(func() { s := ui.NewSignal(3); Throwable("x", s, ThrowableOptions{}) })
	})
	quiet(t, tt)

}

// spaced builds view under a theme with the given spacing.
func spaced(spacing *float32, view func()) func() {
	return func() {
		c := ui.Current()
		root := ui.Column().Style(style.Padding(40))
		// A plain host float has no signal to follow: check it each frame.
		ui.OnFrame(func(ui.Frame) bool {
			th := *c.Theme()
			if th.Spacing != *spacing {
				th.Spacing = *spacing
				c.SetTheme(&th)
			}
			return true
		})
		root.Children(view)
	}
}

func TestDragsFollowSpacing(t *testing.T) {
	spacing, slot, chosen := float32(4), ui.NewSignal(2), -1
	tt := uitest.Open(t, spaced(&spacing, func() {
		Throwable("Tile", slot, ThrowableOptions{})
		SwipeActions([]string{"A", "B"}, &chosen, func() {
			ui.Box().Style(style.Width(300), style.Height(48)).Style(style.Background(style.Palette.Accent)).Label("row")
		})
	}), 600, 300)
	th := ui.LightTheme()
	r := find(t, tt, "row")
	drag(tt, r.X+250, r.Y+24, -200, 0)
	tt.Advance(2 * time.Second)
	before := baseline()
	spacing = 5
	tt.Frame()
	tt.Advance(2 * time.Second)
	if slot.Get() != 2 || !tinted(tt, 40+180+76, 40+40, th.Accent) {
		t.Errorf("tile: slot %d, not at the new third slot", slot.Get())
	}
	if r = find(t, tt, "row"); tinted(tt, int(r.X+120), int(r.Y+24), th.Accent) {
		t.Error("open row did not follow the wider actions")
	}
	cues(t, before)
	quiet(t, tt)

}

func TestCardStackSpacingMidFlight(t *testing.T) {
	spacing, top := float32(4), ui.NewSignal(0)
	tt := uitest.Open(t, spaced(&spacing, func() {
		CardStack(2, top, func(i int) { ui.Box().Style(style.Width(160), style.Height(80)).Label(fmt.Sprint("Card ", i)) }, CardStackOptions{})
	}), 400, 300)
	r := find(t, tt, "Card 0")
	before := baseline()
	drag(tt, r.X+80, r.Y+40, 220, 0)
	tt.Advance(50 * time.Millisecond)
	spacing = 5
	tt.Frame()
	tt.Advance(2 * time.Second)
	if top.Get() != 1 {
		t.Errorf("spacing change mid-flight left top %d", top.Get())
	}
	cues(t, before, sound.Swipe)
	quiet(t, tt)

}

func TestThrowableDirectionChange(t *testing.T) {
	slot := ui.NewSignal(2)
	tt := uitest.Open(t, padded(func() {
		Throwable("Tile", slot, ThrowableOptions{})
	}), 400, 200)
	before := baseline()
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if slot.Get() != 2 {
		t.Errorf("direction change moved slot to %d", slot.Get())
	}
	cues(t, before)
	quiet(t, tt)

}

// catch throws by dx, then holds it mid-flight.
func catch(tt *ui.Tester, x, y, dx float32) {
	drag(tt, x, y, dx, 0)
	tt.Advance(16 * time.Millisecond)
	tt.PressButton(pt(x+dx, y), 0, 1)
	tt.Advance(time.Second)
	tt.MoveTo(ui.Point{X: x + dx + 1, Y: y})
	tt.Advance(100 * time.Millisecond)
}

func TestCaughtDragsWait(t *testing.T) {
	top, chosen, slot := ui.NewSignal(0), -1, ui.NewSignal(0)
	tt := uitest.Open(t, padded(func() {
		ui.Column().Style(style.Gap(40)).Children(func() {
			CardStack(2, top, func(i int) { ui.Box().Style(style.Width(160), style.Height(80)) }, CardStackOptions{})
			SwipeActions([]string{"A", "B"}, &chosen, func() { ui.Box().Style(style.Width(300), style.Height(48)).Label("row") })
			Throwable("Tile", slot, ThrowableOptions{})
		})
	}), 500, 500)
	card, row, tile := find(t, tt, "Card 0"), find(t, tt, "row"), find(t, tt, "Tile")
	before := baseline()
	for _, at := range []struct{ x, y, dx float32 }{
		{card.X + 80, card.Y + 40, 20}, {row.X + 250, row.Y + 24, -20}, {tile.X + 30, tile.Y + 30, 110},
	} {
		catch(tt, at.x, at.y, at.dx)
		if top.Get() != 0 || slot.Get() != 0 {
			t.Errorf("held at %v: top %d, slot %d", at, top.Get(), slot.Get())
		}
		cues(t, before)
		tt.ReleaseButton(pt(at.x+at.dx+1, at.y), 0)
		tt.Advance(2 * time.Second)
	}
	if top.Get() != 0 || slot.Get() == 0 {
		t.Errorf("after release: top %d, slot %d", top.Get(), slot.Get())
	}
	cues(t, before, sound.Drop)
	quiet(t, tt)

}
func TestPullRefresh(t *testing.T) {
	busy := false
	tt := uitest.Open(t, func() {
		PullRefresh(&busy, PullRefreshOptions{}, func() { ui.Box().Style(style.Width(300), style.Height(200)) })
	}, 300, 300)
	r := find(t, tt, "feed")
	drag(tt, 150, 100, 0, 30)
	tt.Advance(time.Second)
	if busy || abs(find(t, tt, "feed").Y-r.Y) > 0.5 {
		t.Fatal("a short pull refreshed or did not spring back")
	}
	before := baseline()
	tt.PressButton(pt(150, 100), 0, 1)
	for i := 1; i <= 8; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.MoveTo(pt(150, 100+float32(i)*24))
	}
	if !tt.HasText("Release to refresh") {
		t.Errorf("past the threshold shows %q", tt.Texts())
	}
	tt.ReleaseButton(pt(150, 292), 0)
	tt.Advance(time.Second)
	if !busy || !tt.HasText("Refreshing…") || find(t, tt, "feed").Y <= r.Y {
		t.Fatalf("busy %v, texts %q", busy, tt.Texts())
	}
	cues(t, before, sound.Pop)
	busy = false
	tt.Frame()
	tt.Advance(time.Second)
	if abs(find(t, tt, "feed").Y-r.Y) > 0.5 {
		t.Error("did not spring back when done")
	}
	quiet(t, tt)

}

func TestMagnet(t *testing.T) {
	tt := uitest.Open(t, padded(func() { Magnet(func() { dot() }, MagnetOptions{}) }), 300, 300)
	r := find(t, tt, "dot")
	tt.MoveTo(ui.Point{X: r.X - 20, Y: r.Y - 20})
	tt.Frame()
	tt.Advance(time.Second)
	if p := find(t, tt, "dot"); p.X >= r.X || p.Y >= r.Y {
		t.Errorf("not pulled toward the pointer: %v from %v", p, r)
	}
	tt.MoveTo(ui.Point{X: 290, Y: 290})
	tt.Frame()
	settles(t, tt, "spring back")
	if p := find(t, tt, "dot"); abs(p.X-r.X) > 0.5 || abs(p.Y-r.Y) > 0.5 {
		t.Errorf("rests at %v, want %v", p, r)
	}
	quiet(t, tt)

}

func TestFollower(t *testing.T) {
	tt := uitest.Open(t, func() { Follower(FollowerOptions{}) }, 300, 200)
	th := ui.LightTheme()
	tt.Advance(time.Second)
	cx, cy := spot(tt, th.Accent)
	if cx < 140 || cx > 160 || cy < 70 || cy > 90 {
		t.Errorf("idle dot at %v,%v, want the center", cx, cy)
	}
	tt.MoveTo(ui.Point{X: 50, Y: 40})
	tt.Frame()
	settles(t, tt, "follow")
	if x, y := spot(tt, th.Accent); x < 45 || x > 55 || y < 35 || y > 45 {
		t.Errorf("dot at %v,%v, want 50,40", x, y)
	}
	quiet(t, tt)

}

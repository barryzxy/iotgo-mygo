package motion

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestRings(t *testing.T) {
	tt := uitest.Open(t, padded(func() { Rings(RingsOptions{}).Label("rings") }), 200, 200)
	r := find(t, tt, "rings")
	moves(t, tt, "rings", func() float32 { return float32(inked(tt, r)) })
	panics(t, "negative count", func() { render(func() { Rings(RingsOptions{Count: -1}) }) })
	quiet(t, tt)

}

func TestMorph(t *testing.T) {
	open := false
	tt := uitest.Open(t, padded(func() {
		Morph("Panel", &open, func() { ui.Text("Inside") })
	}), 400, 300)
	w0 := find(t, tt, "Panel").W
	before := baseline()
	click(t, tt, "Panel")
	if !open {
		t.Fatal("panel did not open")
	}
	cues(t, before, sound.Swipe)
	settles(t, tt, "grow")
	if w := find(t, tt, "Panel").W; w <= 4*w0 || !tt.HasText("Inside") {
		t.Errorf("open: width %v from %v, texts %q", w, w0, tt.Texts())
	}
	click(t, tt, "Panel")
	settles(t, tt, "shrink")
	if w := find(t, tt, "Panel").W; w != w0 || tt.HasText("Inside") {
		t.Errorf("closed: width %v, texts %q", w, tt.Texts())
	}
	quiet(t, tt)

}

func TestSharedMove(t *testing.T) {
	open := ui.NewSignal(-1)
	tt := uitest.Open(t, func() {
		SharedMove([]string{"Alpha", "Beta"}, open, func(i int) { ui.Text(fmt.Sprint("Details ", i)) }, SharedMoveOptions{})
	}, 400, 300)
	row := find(t, tt, "Beta")
	before := baseline()
	click(t, tt, "Beta")
	if open.Get() != 1 {
		t.Fatalf("open %d", open.Get())
	}
	tt.Advance(16 * time.Millisecond)
	flying := find(t, tt, "Beta").Y
	tt.Advance(2 * time.Second)
	if rest := find(t, tt, "Beta").Y; flying <= rest || !tt.HasText("Details 1") {
		t.Errorf("did not fly from the row at %v: %v then %v", row.Y, flying, rest)
	}
	click(t, tt, "Back")
	if open.Get() != -1 {
		t.Fatalf("back left open %d", open.Get())
	}
	cues(t, before, sound.Open, sound.Close)
	panics(t, "open out of range", func() {
		render(func() { o := ui.NewSignal(2); SharedMove([]string{"a"}, o, func(int) {}, SharedMoveOptions{}) })
	})
	quiet(t, tt)

}

func TestShuffle(t *testing.T) {
	items := []string{"a", "b", "c", "d", "e"}
	tt := uitest.Open(t, func() { Shuffle(items, ShuffleOptions{}) }, 300, 400)
	ys := func() []float32 {
		var out []float32
		for _, s := range items {
			out = append(out, find(t, tt, s).Y)
		}
		return out
	}
	start := ys()
	before := baseline()
	click(t, tt, "Shuffle")
	cues(t, before, sound.Swipe)
	settles(t, tt, "rows slide")
	if slices.Equal(start, ys()) {
		t.Error("order did not change")
	}
	panics(t, "duplicate", func() { render(func() { Shuffle([]string{"a", "a"}, ShuffleOptions{}) }) })
	quiet(t, tt)

}

func TestArriveList(t *testing.T) {
	items := []string{"b", "c"}
	tick := ui.NewSignal(uint64(0))
	before := baseline()
	tt := uitest.Open(t, func() { ArriveList(func() []string { tick.Get(); return items }) }, 300, 300)
	cues(t, before)
	y0 := find(t, tt, "b").Y
	items = []string{"a", "b", "c"}
	tick.Set(tick.Get() + 1)
	tt.Frame()
	cues(t, before, sound.Notify)
	settles(t, tt, "arrival")
	if y := find(t, tt, "b").Y; y <= y0 {
		t.Errorf("b did not move down: %v to %v", y0, y)
	}
	tt.Frame()
	cues(t, before, sound.Notify)
	quiet(t, tt)

}

func TestPresence(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := uitest.Open(t, padded(func() { Presence(shown, func() { ui.Text("Hi") }) }), 200, 200)
	find(t, tt, "Hi")
	shown.Set(false)
	tt.Frame()
	settles(t, tt, "exit")
	if tt.HasText("Hi") {
		t.Error("still shown")
	}
	shown.Set(true)
	tt.Frame()
	settles(t, tt, "enter")
	find(t, tt, "Hi")
	quiet(t, tt)

}

func TestExpand(t *testing.T) {
	n := 1
	lines := ui.NewSignal(n)
	tt := uitest.Open(t, func() {
		ui.Box().Label("box").Children(func() {
			Expand(func() {
				ui.DynamicOn(lines.Get, func(n int) {
					for i := range n {
						ui.Text(fmt.Sprint("Line ", i))
					}
				})
			})
		})
	}, 300, 300)
	h1 := find(t, tt, "box").H
	lines.Set(4)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	mid := find(t, tt, "box").H
	settles(t, tt, "grow")
	if h := find(t, tt, "box").H; !(h1 < mid && mid < h) {
		t.Errorf("heights %v, %v, %v", h1, mid, h)
	}
	quiet(t, tt)

}

func TestCrossFade(t *testing.T) {
	b := ui.NewSignal(false)
	tt := uitest.Open(t, padded(func() {
		CrossFade(b, func() { dot() }, func() { ui.Text("Second") })
	}), 200, 200)
	th := ui.LightTheme()
	r := find(t, tt, "dot")
	b.Set(true)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	p := tt.Image().RGBAAt(int(r.X+20), int(r.Y+20))
	if tinted(tt, int(r.X+20), int(r.Y+20), th.Accent) || tinted(tt, int(r.X+20), int(r.Y+20), th.Background) {
		t.Errorf("mid fade pixel %v is not between", p)
	}
	settles(t, tt, "fade")
	if tt.HasText("dot") || !tt.HasText("Second") {
		t.Errorf("after fade %q", tt.Texts())
	}
	quiet(t, tt)

}

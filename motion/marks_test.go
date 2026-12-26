package motion

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// darks counts pixels in r darker than mid gray.
func darks(tt *ui.Tester, r ui.Rect) int {
	img, n := tt.Image(), 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); int(p.R)+int(p.G)+int(p.B) < 3*96 {
				n++
			}
		}
	}
	return n
}

func TestSweep(t *testing.T) {
	run := ui.NewSignal(uint64(0))
	tt := uitest.Open(t, padded(func() { Sweep(run, "Mark this phrase") }), 400, 200)
	r := find(t, tt, "Mark this phrase")
	marked := func() int { return inked(tt, r) - darks(tt, r) }
	start := marked()
	settles(t, tt, "sweep")
	full := marked()
	if full <= start+100 {
		t.Errorf("marker did not grow: %d to %d", start, full)
	}
	if darks(tt, r) < 50 {
		t.Error("marker hides the text")
	}
	run.Set(1)
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	if marked() >= full {
		t.Error("run change did not replay")
	}
	quiet(t, tt)

}

func TestUnderlineGrow(t *testing.T) {
	tt := uitest.Open(t, padded(func() { UnderlineGrow("Read more") }), 300, 200)
	th := ui.LightTheme()
	r := find(t, tt, "Read more")
	line := ui.Rect{X: r.X, Y: r.Y + r.H, W: r.W, H: 6}
	if pixels(tt, line, th.Accent) != 0 {
		t.Error("underline before hover")
	}
	tt.MoveTo(ui.Point{X: r.X + 5, Y: r.Y + 5})
	tt.Frame()
	settles(t, tt, "grow")
	if pixels(tt, line, th.Accent) < int(r.W) {
		t.Error("underline did not span the text")
	}
	tt.MoveTo(ui.Point{X: 290, Y: 190})
	tt.Frame()
	settles(t, tt, "shrink")
	if pixels(tt, line, th.Accent) != 0 {
		t.Error("underline stayed after hover")
	}
	quiet(t, tt)

}

func TestWipe(t *testing.T) {
	run := ui.NewSignal(uint64(0))
	tt := uitest.Open(t, func() { Wipe(run, "Revealed") }, 300, 60)
	r := ui.Rect{W: 300, H: 60}
	if inked(tt, r) != 0 {
		t.Error("text shows before the wipe")
	}
	tt.Advance(300 * time.Millisecond)
	mid := inked(tt, r)
	settles(t, tt, "wipe")
	if full := inked(tt, r); !(0 < mid && mid < full) || !looks(t, tt, "Revealed") {
		t.Errorf("ink %d then %d", mid, full)
	}
	run.Set(1)
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	if looks(t, tt, "Revealed") {
		t.Error("run change did not replay")
	}
	quiet(t, tt)

}

func TestIconSwap(t *testing.T) {
	name := "sun"
	tt := uitest.Open(t, func() { IconSwap(name) }, 100, 100)
	name = "moon"
	tt.Frame()
	settles(t, tt, "swap")
	panics(t, "unknown icon", func() { render(func() { IconSwap("no-such-icon") }) })
	quiet(t, tt)

}

func TestDrawCheck(t *testing.T) {
	run := ui.NewSignal(uint64(0))
	before := baseline()
	tt := uitest.Open(t, padded(func() { DrawCheck("Saved", run) }), 200, 200)
	th := ui.LightTheme()
	r := find(t, tt, "Saved")
	if tt.FrameRequested() || pixels(tt, r, th.Success) != 0 {
		t.Error("draws before its run changes")
	}
	run.Set(1)
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	mid := pixels(tt, r, th.Success)
	settles(t, tt, "check")
	if full := pixels(tt, r, th.Success); !(0 < mid && mid < full) {
		t.Errorf("check ink %d then %d", mid, full)
	}
	cues(t, before, sound.Success)
	quiet(t, tt)

}

func TestTextShimmer(t *testing.T) {
	tt := uitest.Open(t, padded(func() { TextShimmer("Loading the feed", TextShimmerOptions{}) }), 400, 200)
	r := find(t, tt, "Loading the feed")
	moves(t, tt, "shimmer", func() float32 {
		img, sum := tt.Image(), 0
		for x := int(r.X); x < int(r.X+r.W); x++ {
			for y := int(r.Y); y < int(r.Y+r.H); y++ {
				if p := img.RGBAAt(x, y); p.R < 60 {
					sum += x
				}
			}
		}
		return float32(sum)
	})
	quiet(t, tt)

}

// TestTextShimmerReduceMotion checks the sweep stops and the static resting
// text stays under a reduced-motion preference.
func TestTextShimmerReduceMotion(t *testing.T) {
	tt := uitest.Open(t, padded(func() {
		TextShimmer("Hold on", TextShimmerOptions{})
	}), 400, 200)
	stillUnderReduceMotion(t, tt, "text shimmer")
	if !tt.HasText("Hold on") {
		t.Errorf("static text missing under reduced motion: %q", tt.Texts())
	}
	quiet(t, tt)

}

func TestMagnify(t *testing.T) {
	picked := -1
	items := []MagnifyItem{{"house", "Home"}, {"mail", "Mail"}, {"camera", "Camera"}, {"music", "Music"}, {"settings", "Settings"}}
	tt := uitest.Open(t, padded(func() { Magnify(items, &picked, MagnifyOptions{}) }), 500, 200)
	home, last := find(t, tt, "Home"), find(t, tt, "Settings")
	tt.MoveTo(ui.Point{X: home.X + home.W/2, Y: home.Y + home.H/2})
	tt.Frame()
	settles(t, tt, "magnify")
	if w := find(t, tt, "Home").W; w < home.W*1.5 || find(t, tt, "Settings").W != last.W {
		t.Errorf("near %v, far %v", w, find(t, tt, "Settings").W)
	}
	before := baseline()
	click(t, tt, "Mail")
	if picked != 1 {
		t.Errorf("picked %d", picked)
	}
	cues(t, before, sound.Tap)
	panics(t, "bad icon", func() {
		render(func() { p := 0; Magnify([]MagnifyItem{{"no-such-icon", "x"}}, &p, MagnifyOptions{}) })
	})
	quiet(t, tt)

}

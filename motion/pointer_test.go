package motion

import (
	"math"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func nan() float64 { return math.NaN() }

func TestFlipCard(t *testing.T) {
	flipped := ui.NewSignal(false)
	tt := uitest.Open(t, padded(func() {
		FlipCard("Card", flipped, func() { ui.Text("Front") }, func() { ui.Text("Back") })
	}), 300, 200)
	before := baseline()
	click(t, tt, "Card")
	if !flipped.Get() {
		t.Fatal("card did not flip")
	}
	cues(t, before, sound.Swipe)
	w0 := find(t, tt, "Front").W
	tt.Advance(50 * time.Millisecond)
	if find(t, tt, "Front").W == w0 {
		t.Error("card did not turn")
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() || tt.HasText("Front") || !tt.HasText("Back") {
		t.Errorf("after the turn: pending %v, texts %q", tt.FrameRequested(), tt.Texts())
	}
	tall := ui.NewSignal(false)
	tt2 := uitest.Open(t, padded(func() {
		FlipCard("Tall", tall, func() { ui.Text("One") }, func() {
			ui.Text("A")
			ui.Text("B")
			ui.Text("C")
		})
	}), 300, 300)
	card, line := find(t, tt2, "Tall"), find(t, tt2, "One").H
	if card.H < 3*line {
		t.Errorf("card %v tall cannot hold a three-line back", card.H)
	}
	tt2.ClickAt(ui.Point{X: card.X + 5, Y: card.Y + card.H - 3})
	if !tall.Get() {
		t.Fatal("a click near the bottom did not flip")
	}
	tt2.Advance(2 * time.Second)
	if last := find(t, tt2, "C"); last.Y+last.H > card.Y+card.H {
		t.Errorf("back face spills: card %v, last line %v", card, last)
	}
	panics(t, "nil flipped", func() { render(func() { FlipCard("x", nil, func() {}, func() {}) }) })
	quiet(t, tt)

	quiet(t, tt2)

}

func TestTiltCard(t *testing.T) {
	tt := uitest.Open(t, padded(func() {
		TiltCard(func() { ui.Box().Style(s.Width(120), s.Height(80)).Label("face") }, TiltCardOptions{})
	}), 300, 220)
	flat := find(t, tt, "face")
	tt.MoveTo(ui.Point{X: flat.X + 5, Y: flat.Y + 5})
	tt.Advance(time.Second)
	if find(t, tt, "face") == flat {
		t.Error("card did not tilt toward the pointer")
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	settles(t, tt, "spring flat")
	if r := find(t, tt, "face"); math.Abs(float64(r.W-flat.W)) > 0.5 || math.Abs(float64(r.H-flat.H)) > 0.5 {
		t.Errorf("rests at %v, flat was %v", r, flat)
	}
	quiet(t, tt)

}

// TestTiltCardHoverScale checks a hover pop widens the face, and a reduced
// motion host keeps it at its resting size.
func TestTiltCardHoverScale(t *testing.T) {
	tt := uitest.Open(t, padded(func() {
		TiltCard(func() { ui.Box().Style(s.Width(100), s.Height(60)).Label("face") }, TiltCardOptions{HoverScale: 1.2})
	}), 300, 220)
	flat := find(t, tt, "face")
	tt.MoveTo(ui.Point{X: flat.X + flat.W/2, Y: flat.Y + flat.H/2})
	tt.Frame()
	settles(t, tt, "hover pop")
	if w := find(t, tt, "face").W; w <= flat.W+0.5 {
		t.Errorf("hover pop did not widen: %v vs flat %v", w, flat.W)
	}
	stillUnderReduceMotion(t, tt, "tilt")
	if r := find(t, tt, "face"); math.Abs(float64(r.W-flat.W)) > 0.6 {
		t.Errorf("reduce-motion kept the pop: %v vs flat %v", r.W, flat.W)
	}
	quiet(t, tt)

}

func TestHoverZoom(t *testing.T) {
	tt := uitest.Open(t, padded(func() {
		HoverZoom(func() {
			ui.Box().Style(s.Width(100), s.Height(60)).Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Box().Style(s.Width(50), s.Height(30)).Label("pic") })
		})
	}), 300, 200)
	r := find(t, tt, "pic")
	tt.MoveTo(ui.Point{X: r.X + 25, Y: r.Y + 15})
	tt.Frame()
	settles(t, tt, "zoom in")
	if w := find(t, tt, "pic").W; w < 52.9 {
		t.Errorf("hovered width %v, want 53", w)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	settles(t, tt, "zoom out")
	if w := find(t, tt, "pic").W; w != 50 {
		t.Errorf("rest width %v", w)
	}
	quiet(t, tt)

}

func TestParallax(t *testing.T) {
	tt := uitest.Open(t, func() {
		Parallax([]float32{0, 1}, func(i int) {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Box().Style(s.Width(20), s.Height(20)).Label([]string{"far", "near"}[i]) })
		}, ParallaxOptions{})
	}, 300, 200)
	x0 := find(t, tt, "near").X
	tt.MoveTo(ui.Point{X: 5, Y: 80})
	tt.Advance(time.Second)
	left := find(t, tt, "near").X
	tt.MoveTo(ui.Point{X: 295, Y: 80})
	tt.Advance(time.Second)
	right := find(t, tt, "near").X
	if left <= x0 || right >= x0 || find(t, tt, "far").X != x0 {
		t.Errorf("near %v, left %v, right %v, far %v", x0, left, right, find(t, tt, "far").X)
	}
	panics(t, "NaN depth", func() {
		render(func() { Parallax([]float32{float32(nan())}, func(int) {}, ParallaxOptions{}) })
	})
	quiet(t, tt)

}

func TestMarquee(t *testing.T) {
	tt := uitest.Open(t, func() {
		Marquee(MarqueeOptions{}, func() { ui.Text("News") }).Style(s.Width(200))
	}, 300, 80)
	// Find gives the posed box, which no clip cuts: scrolling shows in x.
	shown := func() float32 { return find(t, tt, "News").X }
	tt.Advance(50 * time.Millisecond)
	x0 := shown()
	tt.Advance(200 * time.Millisecond)
	if x1 := shown(); x1 >= x0 {
		t.Fatalf("did not scroll: %v to %v", x0, x1)
	}
	tt.MoveTo(ui.Point{X: 100, Y: 10})
	tt.Frame()
	paused := shown()
	tt.Advance(500 * time.Millisecond)
	if x := shown(); x != paused || tt.FrameRequested() {
		t.Errorf("hover did not pause: %v to %v, pending %v", paused, x, tt.FrameRequested())
	}
	tt.MoveTo(ui.Point{X: 290, Y: 70})
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if shown() == paused {
		t.Error("did not resume after hover")
	}
	wide := uitest.Open(t, func() {
		Marquee(MarqueeOptions{}, func() { ui.Text("Hi") }).Style(s.Width(300))
	}, 300, 40)
	for range 12 {
		wide.Advance(170 * time.Millisecond)
		if n := inked(wide, ui.Rect{X: 220, W: 80, H: 30}); n == 0 {
			t.Fatal("short content left the right of a wide marquee empty")
		}
	}
	for _, rm := range []bool{false, true} {
		odd := uitest.Open(t, func() {
			Marquee(MarqueeOptions{}, func() { ui.Box().Style(s.Width(24.4), s.Height(24.4)).Style(s.Background(s.Palette.Accent)) }).Style(s.Width(112.8))
		}, 200, 60)
		odd.SetPreferences(ui.Preferences{ReduceMotion: rm})
		odd.MoveTo(ui.Point{X: 10, Y: 10})
		odd.Frame()
		odd.Advance(time.Second)
		if odd.FrameRequested() {
			t.Errorf("fractional sizes, paused, reduce motion %v: keeps rebuilding", rm)
		}
		quiet(t, odd)
	}
	panics(t, "negative speed", func() { render(func() { Marquee(MarqueeOptions{Speed: -1}, func() {}) }) })
	quiet(t, tt)
	quiet(t, wide)
}

func TestVerticalMarquee(t *testing.T) {
	tt := uitest.Open(t, func() {
		VerticalMarquee(VerticalMarqueeOptions{Height: 60}, func() { ui.Text("Line") })
	}, 300, 120)
	tt.Advance(50 * time.Millisecond)
	y0 := find(t, tt, "Line").Y
	tt.Advance(500 * time.Millisecond)
	if y1 := find(t, tt, "Line").Y; y1 >= y0 {
		t.Errorf("did not scroll up: %v to %v", y0, y1)
	}
	loops(t, tt, "vertical marquee")
	panics(t, "NaN height", func() {
		render(func() { VerticalMarquee(VerticalMarqueeOptions{Height: float32(nan())}, func() {}) })
	})
	quiet(t, tt)

}

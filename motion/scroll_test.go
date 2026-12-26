package motion

import (
	"fmt"
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestScrollProgress(t *testing.T) {
	st := ui.NewScrollState()
	tt := uitest.Open(t, func() {
		ScrollProgress("Read", st, ScrollProgressOptions{}).Style(style.Width(200))
		ui.ScrollView().TrackScroll(st).Style(style.Height(1)).Children(func() {
			ui.Box().Style(style.Height(100))
		})
	}, 200, 40)
	th := ui.LightTheme()
	tt.Frame()
	tt.Advance(time.Second)
	st.ScrollTo(0, 50)
	tt.Frame()
	settles(t, tt, "bar")
	if !tinted(tt, 90, 1, th.Accent) || tinted(tt, 110, 1, th.Accent) {
		t.Error("bar does not end at half")
	}
	st.ScrollTo(0, math.MaxFloat32)
	tt.Frame()
	tt.Advance(time.Second)
	if !tinted(tt, 198, 1, th.Accent) {
		t.Error("bar not full at the end")
	}
	quiet(t, tt)

}

// TestScrollProgressOptions checks a custom fill color paints the bar and that
// a reduced-motion host settles without a running spring.
func TestScrollProgressOptions(t *testing.T) {
	st := ui.NewScrollState()
	red := style.RGB(220, 40, 40)
	tt := uitest.Open(t, func() {
		ScrollProgress("Read", st, ScrollProgressOptions{Color: red}).Style(style.Width(200))
		ui.ScrollView().TrackScroll(st).Style(style.Height(1)).Children(func() {
			ui.Box().Style(style.Height(200))
		})
	}, 200, 40)
	tt.Frame()
	tt.Advance(time.Second)
	st.ScrollTo(0, 80)
	tt.Frame()
	settles(t, tt, "colored bar")
	if !tinted(tt, 60, 1, red) {
		t.Errorf("custom fill color not painted: %q", tt.Texts())
	}
	stillUnderReduceMotion(t, tt, "scroll progress")
	quiet(t, tt)

}

func TestScrollProgressFollowsTheWheel(t *testing.T) {
	st := ui.NewScrollState()
	tt := uitest.Open(t, func() {
		ScrollProgress("Read", st, ScrollProgressOptions{}).Style(style.Width(200))
		ui.ScrollView().TrackScroll(st).Style(style.Height(100)).Children(func() {
			for i := range 20 {
				ui.Text(fmt.Sprint("Line ", i))
			}
		})
	}, 200, 140)
	tt.Scroll(ui.Point{X: 100, Y: 60}, 0, 150)
	tt.Advance(time.Second)
	if st.Y() <= 0 || !tinted(tt, 5, 1, ui.LightTheme().Accent) {
		t.Errorf("wheel scroll: Y %v, bar empty", st.Y())
	}
	quiet(t, tt)

}

func TestScrollProgressFollowsContent(t *testing.T) {
	st := ui.NewScrollState()
	n := ui.NewSignal(20)
	tt := uitest.Open(t, func() {
		ScrollProgress("Read", st, ScrollProgressOptions{}).Style(style.Width(200))
		ui.ScrollView().TrackScroll(st).Style(style.Height(100)).Children(func() {
			ui.DynamicOn(n.Get, func(rows int) {
				for i := range rows {
					ui.Text(fmt.Sprint("Line ", i))
				}
			})
		})
	}, 200, 140)
	tt.Scroll(ui.Point{X: 100, Y: 60}, 0, 100)
	tt.Advance(time.Second)
	half := st.Y() / st.MaxY()
	n.Set(80)
	tt.Frame()
	tt.Advance(time.Second)
	want := st.Y() / st.MaxY()
	x := int(200 * (half + want) / 2)
	if want >= half || tinted(tt, x, 1, ui.LightTheme().Accent) {
		t.Errorf("bar kept %v of the old content; want %v", half, want)
	}
	quiet(t, tt)

}

func TestScrollFade(t *testing.T) {
	st := ui.NewScrollState()
	tt := uitest.Open(t, padded(func() {
		ui.ScrollView().TrackScroll(st).Style(style.Height(200)).Children(func() {
			ScrollFade(st, ScrollFadeOptions{}, func() { dot() })
			ui.Box().Style(style.Height(400))
		})
	}), 200, 200)
	th := ui.LightTheme()
	tt.Frame()
	tt.Advance(time.Second)
	r := find(t, tt, "dot")
	if !tinted(tt, int(r.X+20), int(r.Y+20), th.Accent) {
		t.Error("not opaque at the top")
	}
	st.ScrollTo(0, 80)
	tt.Frame()
	tt.Advance(time.Second)
	if !tinted(tt, int(r.X+20), int(r.Y+10), th.Background) {
		t.Error("not gone after the distance")
	}
	quiet(t, tt)

}

func TestScrollReveal(t *testing.T) {
	st := ui.NewScrollState()
	tt := uitest.Open(t, func() {
		ui.ScrollView().TrackScroll(st).Style(style.Height(120)).Children(func() {
			ScrollReveal(10, func(i int) {
				ui.Box().Style(style.Width(100), style.Height(30), style.Background(style.Palette.Accent)).Label(fmt.Sprint("Row ", i))
			})
		})
	}, 200, 120)
	th := ui.LightTheme()
	settles(t, tt, "first rows")
	if r := find(t, tt, "Row 0"); !tinted(tt, int(r.X+50), int(r.Y+15), th.Accent) {
		t.Error("row in view not revealed")
	}
	st.ScrollTo(0, math.MaxFloat32)
	tt.Frame()
	tt.Frame()
	r := find(t, tt, "Row 9")
	if tinted(tt, int(r.X+50), int(r.Y+r.H/2), th.Accent) {
		t.Error("row 9 shown before it arrived")
	}
	settles(t, tt, "row 9")
	if r := find(t, tt, "Row 9"); !tinted(tt, int(r.X+50), int(r.Y+r.H/2), th.Accent) {
		t.Error("row 9 never revealed")
	}
	quiet(t, tt)

}

func TestSequence(t *testing.T) {
	run := ui.NewSignal(uint64(0))
	tt := uitest.Open(t, padded(func() {
		Sequence(run, "Welcome", "Three steps to start.", SequenceOptions{})
	}), 400, 300)
	title, act := find(t, tt, "Welcome").Y, find(t, tt, "Continue").Y
	tt.Advance(200 * time.Millisecond)
	if dt, da := title-find(t, tt, "Welcome").Y, act-find(t, tt, "Continue").Y; dt <= da {
		t.Errorf("title moved %v, action %v: not in order", dt, da)
	}
	settles(t, tt, "sequence")
	rest := find(t, tt, "Welcome").Y
	run.Set(1)
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	if find(t, tt, "Welcome").Y <= rest {
		t.Error("run change did not replay")
	}
	tt.Advance(2 * time.Second)
	before := baseline()
	click(t, tt, "Continue")
	cues(t, before, sound.Tap)
	quiet(t, tt)

}

func TestKeyPath(t *testing.T) {
	tt := uitest.Open(t, padded(func() { KeyPath() }), 300, 200)
	th := ui.LightTheme()
	moves(t, tt, "key path", func() float32 { x, y := spot(tt, th.Accent); return x + 1000*y })
	stillUnderReduceMotion(t, tt, "key path")
	quiet(t, tt)

}

func TestArcCounter(t *testing.T) {
	v := 75.0
	tt := uitest.Open(t, padded(func() { ArcCounter("Score", v, 100, ArcCounterOptions{}) }), 300, 300)
	th := ui.LightTheme()
	r := find(t, tt, "Score")
	arc := func() int { return pixels(tt, r, th.Accent) }
	number := func() float64 {
		for _, s := range tt.Texts() {
			if n, err := strconv.ParseFloat(s, 64); err == nil {
				return n
			}
		}
		t.Fatalf("no number in %q", tt.Texts())
		return 0
	}
	if arc() != 0 || number() != 0 {
		t.Errorf("starts with arc %d, number %v", arc(), number())
	}
	tt.Advance(200 * time.Millisecond)
	mid, n := arc(), number()
	settles(t, tt, "arc")
	if !(0 < mid && mid < arc()) || !(0 < n && n < 75) || number() != 75 {
		t.Errorf("arc %d then %d, number %v then %v", mid, arc(), n, number())
	}
	panics(t, "over total", func() { render(func() { ArcCounter("x", 2, 1, ArcCounterOptions{}) }) })
	quiet(t, tt)

}

// pixels counts the pixels in r that are exactly k.
func pixels(tt *ui.Tester, r ui.Rect, k style.Color) int {
	img, n := tt.Image(), 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); p.R == k.R && p.G == k.G && p.B == k.B {
				n++
			}
		}
	}
	return n
}

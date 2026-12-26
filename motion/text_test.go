package motion

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTypewriter(t *testing.T) {
	text := "Hi there you"
	rev := ui.NewSignal(uint64(0))
	before := baseline()
	tt := uitest.Open(t, func() { Typewriter(func() string { rev.Get(); return text }, TypewriterOptions{}) }, 300, 80)
	tt.Advance(160 * time.Millisecond)
	part := find(t, tt, text).W
	tt.Advance(time.Second)
	full := find(t, tt, text).W
	if part <= 0 || part >= full/2 {
		t.Errorf("typed widths %v then %v", part, full)
	}
	cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	text = "New"
	rev.Set(rev.Get() + 1)
	tt.Frame()
	if w := find(t, tt, "New").W; w > 0 {
		t.Errorf("new text did not restart: %v wide", w)
	}
	loops(t, tt, "caret")
	if find(t, tt, "New").W == 0 {
		t.Error("new text never typed")
	}
	before = baseline()
	burst := uitest.Open(t, func() { Typewriter(func() string { return "a b c d" }, TypewriterOptions{Every: time.Millisecond}) }, 300, 80)
	burst.Advance(20 * time.Millisecond)
	cues(t, before, sound.Tick, sound.Tick, sound.Tick, sound.Tick)
	panics(t, "empty", func() { render(func() { Typewriter(func() string { return "" }, TypewriterOptions{}) }) })
	quiet(t, tt)

	quiet(t, burst)

}

func TestScramble(t *testing.T) {
	tt := uitest.Open(t, func() { Scramble("CRYCHIC", ScrambleOptions{}) }, 300, 80)
	if looks(t, tt, "CRYCHIC") {
		t.Error("starts settled")
	}
	settles(t, tt, "scramble")
	if !looks(t, tt, "CRYCHIC") {
		t.Error("never settled")
	}
	tt2 := uitest.Open(t, func() { Scramble("AB C", ScrambleOptions{Glyphs: "#"}) }, 300, 80)
	if !looks(t, tt2, "## #") {
		t.Error("custom glyphs not drawn")
	}
	// A longer Duration is still noisy where the default short one has settled.
	slow := uitest.Open(t, func() { Scramble("CRYCHIC", ScrambleOptions{Duration: 4 * time.Second}) }, 300, 80)
	slow.Advance(700 * time.Millisecond)
	if looks(t, slow, "CRYCHIC") {
		t.Error("long duration settled too early")
	}
	quiet(t, tt)

	quiet(t, tt2)

	quiet(t, slow)

}

func TestWordRotate(t *testing.T) {
	tt := uitest.Open(t, func() {
		WordRotate([]string{"fast", "calm"}, WordRotateOptions{Every: time.Second})
	}, 300, 80)
	find(t, tt, "fast")
	tt.Advance(1100 * time.Millisecond)
	find(t, tt, "calm")
	tt.Advance(time.Second)
	find(t, tt, "fast")
	if !tt.FrameRequested() && !tt.Animating() {
		t.Error("rotation stopped requesting frames")
	}
	panics(t, "empty word", func() { render(func() { WordRotate([]string{""}, WordRotateOptions{}) }) })
	quiet(t, tt)

}

func TestWordFade(t *testing.T) {
	tt := uitest.Open(t, func() { WordFade("one two three") }, 300, 80)
	y0 := find(t, tt, "three").Y
	settles(t, tt, "words")
	if y1 := find(t, tt, "three").Y; y0 <= y1 {
		t.Errorf("last word did not rise: %v to %v", y0, y1)
	}
	panics(t, "blank", func() { render(func() { WordFade("  ") }) })
	quiet(t, tt)

}

func TestLetterPull(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Padding(30)).Children(func() { LetterPull("iotgo-mygo") })
	}, 300, 120)
	r := find(t, tt, "iotgo-mygo")
	if n := inked(tt, r); n != 0 {
		t.Errorf("starts with %d pixels inked", n)
	}
	settles(t, tt, "letters")
	if n := inked(tt, r); n < 50 {
		t.Errorf("letters never landed: %d pixels", n)
	}
	quiet(t, tt)

}

func TestWaveText(t *testing.T) {
	tt := uitest.Open(t, func() { WaveText("Wave") }, 300, 80)
	r := find(t, tt, "Wave")
	a := inkRows(tt, r)
	tt.Advance(300 * time.Millisecond)
	if slices.Equal(a, inkRows(tt, r)) {
		t.Error("letters did not move")
	}
	loops(t, tt, "wave")
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if tt.FrameRequested() {
		t.Error("reduced motion still waves")
	}
	quiet(t, tt)

}

// inkRows counts inked pixels per row of r.
func inkRows(tt *ui.Tester, r ui.Rect) []int {
	bg, img := ui.LightTheme().Background, tt.Image()
	var rows []int
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		n := 0
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); p.R != bg.R || p.G != bg.G || p.B != bg.B {
				n++
			}
		}
		rows = append(rows, n)
	}
	return rows
}

// looks compares tt's frame with a plain Text of s.
//
// 参照窗也得收 t：它以前开完就丢，一次测试漏十几扇从不 Close 的窗；走 uitest.Open
// 既把它们逐扇关掉，也让「纯 Text 该画成什么样」这一基准自己经得起收尾的四项检查。
func looks(t *testing.T, tt *ui.Tester, s string, features ...string) bool {
	b := tt.Image().Bounds()
	ref := uitest.Open(t, func() {
		ui.Text(s).Style(style.FontFeatures(strings.Join(features, ",")))
	}, float32(b.Dx()), float32(b.Dy()))
	r := ui.Rect{W: float32(b.Dx()), H: float32(b.Dy())}
	return slices.Equal(inkRows(tt, r), inkRows(ref, r))
}

func TestNumberTicker(t *testing.T) {
	val := ui.NewSignal(1000.0)
	tt := uitest.Open(t, func() { NumberTicker(val.Get, NumberTickerOptions{}) }, 300, 80)
	if !looks(t, tt, "0", "tnum") {
		t.Error("does not start at 0")
	}
	tt.Advance(300 * time.Millisecond)
	if looks(t, tt, "0", "tnum") || looks(t, tt, "1000", "tnum") {
		t.Error("no count between 0 and 1000")
	}
	tt.Advance(time.Second)
	if !looks(t, tt, "1000", "tnum") {
		t.Error("does not end at 1000")
	}
	val.Set(500)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if looks(t, tt, "500", "tnum") || looks(t, tt, "1000", "tnum") {
		t.Error("no count between 1000 and 500")
	}
	settles(t, tt, "count down")
	if !looks(t, tt, "500", "tnum") {
		t.Error("does not end at 500")
	}
	val2 := ui.NewSignal(2.5)
	tt2 := uitest.Open(t, func() { NumberTicker(val2.Get, NumberTickerOptions{From: 2.5, Format: "%.1f"}) }, 300, 80)
	if !looks(t, tt2, "2.5", "tnum") || tt2.FrameRequested() {
		t.Error("format or from ignored")
	}
	val2.Set(12.6)
	tt2.Advance(2 * time.Second)
	if !looks(t, tt2, "12.6", "tnum") {
		t.Errorf("formatted count stuck: %q", tt2.Texts())
	}
	panics(t, "NaN", func() { render(func() { NumberTicker(func() float64 { return math.NaN() }, NumberTickerOptions{}) }) })
	quiet(t, tt)

	quiet(t, tt2)

}

func TestRollingDigits(t *testing.T) {
	v := int64(41)
	rev := ui.NewSignal(uint64(0))
	tt := uitest.Open(t, func() { RollingDigits(func() int64 { rev.Get(); return v }) }, 300, 80)
	find(t, tt, "41")
	v = 42
	rev.Set(rev.Get() + 1)
	tt.Frame()
	settles(t, tt, "roll")
	find(t, tt, "42")
	quiet(t, tt)

}

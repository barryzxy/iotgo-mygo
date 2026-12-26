package fx

import (
	"math"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestScenesMove2(t *testing.T) {
	hi := func() func() { return func() { ui.Text("Hi") } }
	ends := ui.Point{X: 0.1, Y: 0.7}
	scenes := []struct {
		name string
		view func() ui.Element
	}{
		{"Waves", func() ui.Element { return Waves(hi()) }},
		{"Blob", func() ui.Element { return Blob(hi()) }},
		{"OrbitRings", func() ui.Element { return OrbitRings(hi()) }},
		{"DotGlobe", func() ui.Element { return DotGlobe(hi()) }},
		{"Beam", func() ui.Element { return Beam(ends, ui.Point{X: 0.9, Y: 0.7}, hi()) }},
		{"ShimmerSurface", func() ui.Element { return ShimmerSurface(hi()) }},
		{"Grain", func() ui.Element { return Grain(hi()) }},
		{"Vignette", func() ui.Element { return Vignette(hi()) }},
		{"Scanlines", func() ui.Element { return Scanlines(hi()) }},
		{"Halftone", func() ui.Element { return Halftone(hi()) }},
		{"Stripes", func() ui.Element { return Pattern(PatternOptions{}, hi()) }},
		{"Checks", func() ui.Element { return Pattern(PatternOptions{Kind: Checks}, hi()) }},
		{"MatrixRain", func() ui.Element { return MatrixRain(hi()) }},
		{"LightRays", func() ui.Element { return LightRays(hi()) }},
		{"ConicSpin", func() ui.Element { return ConicSpin(hi()) }},
		{"Plasma", func() ui.Element { return Plasma(hi()) }},
		{"Mesh", func() ui.Element { return Mesh(hi()) }},
	}
	for _, s := range scenes {
		t.Run(s.name, func(t *testing.T) {
			if s.name == "Plasma" {
				tt := still(t, Plasma)
				if !tt.FrameRequested() {
					t.Error("plasma did not request frames")
				}
				return
			}
			checkScene(t, s.name, "scene", s.view)
		})
	}
}

// 在静止状态下仍会渲染一个 300 x 160 的空场景。
//
// 收 t 才能走 uitest.Open：这一扇窗是 fx 那二十几个场景共用的底，静止态里起了一个
// 永不重跑的 watch 或在装配轮次外读了信号，都该在这儿红一次。
func still(t *testing.T, view func(content func()) ui.Element) *ui.Tester {
	fill := func() { ui.Box().Style(style.Width(style.Fill), style.MinHeight(style.Fill)).IgnoreInput(true) }
	return uitest.Open(t, func() {
		ui.Column().Style(style.Height(160), style.Width(style.Fill)).Children(func() {
			view(fill)
		})
	}, 300, 160)
}

// 权重表示 r 的像素距离 bg 的总距离。
func weight(tt *ui.Tester, r ui.Rect, bg style.Color) int {
	img, n := tt.Image(), 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			n += abs(int(p.R)-int(bg.R)) + abs(int(p.G)-int(bg.G)) + abs(int(p.B)-int(bg.B))
		}
	}
	return n
}

func abs(v int) int { return max(v, -v) }

func TestWavesSpanTheWidth(t *testing.T) {
	tt := still(t, Waves)
	if ink(tt, ui.Rect{W: 6, H: 160}) == 0 || ink(tt, ui.Rect{X: 294, W: 6, H: 160}) == 0 {
		t.Error("lines do not reach both edges")
	}
}

func TestBlobSitsInTheMiddle(t *testing.T) {
	tt := still(t, Blob)
	if ink(tt, ui.Rect{X: 145, Y: 75, W: 10, H: 10}) != 100 || ink(tt, ui.Rect{W: 60, H: 30}) != 0 {
		t.Error("blob not centered")
	}
}

func TestOrbitRingsDrawRings(t *testing.T) {
	tt := still(t, OrbitRings)
	for i := range 3 {
		d := 80 * float32(i+1) / 3.5
		if ink(tt, ui.Rect{X: 150 - d - 1, Y: 79, W: 3, H: 3}) == 0 || ink(tt, ui.Rect{X: 149, Y: 80 + d - 1, W: 3, H: 3}) == 0 {
			t.Errorf("ring %d missing at radius %.1f", i, d)
		}
	}
	if ink(tt, ui.Rect{X: 140, Y: 70, W: 4, H: 4}) != 0 {
		t.Error("ink between the center and the first ring")
	}
}

func TestDotGlobeIsRound(t *testing.T) {
	tt := still(t, DotGlobe)
	if ink(tt, ui.Rect{W: 80, H: 160}) != 0 || ink(tt, ui.Rect{X: 100, W: 100, H: 160}) == 0 {
		t.Error("dots fall outside the sphere")
	}
}

func TestBeam(t *testing.T) {
	th := ui.LightTheme()
	tt := uitest.Open(t, func() {
		Beam(ui.Point{X: 0.1, Y: 0.8}, ui.Point{X: 0.9, Y: 0.8}, func() {}).Style(style.Height(160))
	}, 300, 160)
	if !lit(tt, 30, 128, th.Background) || !lit(tt, 270, 128, th.Background) {
		t.Error("anchors not drawn")
	}
	lightest := 0
	for range 10 {
		tt.Advance(250 * time.Millisecond)
		lightest = max(lightest, count(tt, ui.Rect{W: 300, H: 160}, th.Accent))
	}
	if lightest == 0 {
		t.Error("no light ran along the beam")
	}
	panics(t, "anchor past the box", func() { render(func() { Beam(ui.Point{X: 1.2}, ui.Point{}, func() {}) }) })
	nan := float32(math.NaN())
	panics(t, "NaN anchor", func() { render(func() { Beam(ui.Point{}, ui.Point{X: nan}, func() {}) }) })
}

func TestShimmerSurfaceSheen(t *testing.T) {
	tt := still(t, ShimmerSurface)
	s := ui.LightTheme().Surface
	if !near(tt.Image().RGBAAt(150, 80), s) {
		t.Fatalf("surface %v at rest", tt.Image().RGBAAt(150, 80))
	}
	for range 8 {
		tt.Advance(500 * time.Millisecond)
		sheen := tt.Image().RGBAAt(150, 80)
		if int(sheen.R)+int(sheen.G)+int(sheen.B) > int(s.R)+int(s.G)+int(s.B)+2 {
			return
		}
	}
	t.Errorf("sheen never lifted the surface from %v", s)
}

// near 报告 p 是否在每个通道 2 的范围内与 k 匹配。
func near(p interface{ RGBA() (r, g, b, a uint32) }, k style.Color) bool {
	r, g, b, _ := p.RGBA()
	return abs(int(r>>8)-int(k.R)) <= 2 && abs(int(g>>8)-int(k.G)) <= 2 && abs(int(b>>8)-int(k.B)) <= 2
}

func TestGrainIsFaintAndSparse(t *testing.T) {
	n := ink(still(t, Grain), ui.Rect{W: 300, H: 160})
	if n == 0 || n > 300*160/4 {
		t.Errorf("%d grain pixels", n)
	}
}

func TestVignetteDarkensCorners(t *testing.T) {
	tt := still(t, Vignette)
	bg := ui.LightTheme().Background
	if !near(tt.Image().RGBAAt(150, 80), bg) || !(weight(tt, ui.Rect{X: 12, Y: 12, W: 4, H: 4}, bg) > 16*30) {
		t.Error("edges not darker than the middle")
	}
}

func TestScanlinesAreLevel(t *testing.T) {
	tt := still(t, Scanlines)
	tt.Advance(time.Second)
	img := tt.Image()
	for y := 10; y < 150; y++ {
		if img.RGBAAt(20, y) != img.RGBAAt(280, y) {
			t.Fatalf("row %d differs across", y)
		}
	}
	if ink(tt, ui.Rect{X: 20, W: 1, H: 160}) == 0 {
		t.Error("no lines")
	}
}

func TestHalftoneFollowsItsGradient(t *testing.T) {
	tt := still(t, Halftone)
	if l, r := ink(tt, ui.Rect{W: 75, H: 160}), ink(tt, ui.Rect{X: 225, W: 75, H: 160}); l >= r {
		t.Errorf("left %d px, right %d px: dots should grow rightward", l, r)
	}
}

func TestPatternKinds(t *testing.T) {
	stripes := still(t, func(f func()) ui.Element { return Pattern(PatternOptions{}, f) })
	checks := still(t, func(f func()) ui.Element { return Pattern(PatternOptions{Kind: Checks}, f) })
	if shot(stripes) == shot(checks) || ink(checks, ui.Rect{W: 300, H: 160}) == 0 {
		t.Error("kinds look alike")
	}
	panics(t, "unknown kind", func() {
		render(func() { Pattern(PatternOptions{Kind: 7}, func() {}) })
	})
}

func TestMatrixRainIsGreen(t *testing.T) {
	tt := still(t, MatrixRain)
	img, n := tt.Image(), 0
	for y := range 160 {
		for x := range 300 {
			if p := img.RGBAAt(x, y); int(p.G) > int(p.R)+20 && int(p.G) > int(p.B)+20 {
				n++
			}
		}
	}
	if n < 20 {
		t.Errorf("%d green glyph pixels", n)
	}
}

func TestLightRaysFanFromTheCorner(t *testing.T) {
	tt := still(t, LightRays)
	bg := ui.LightTheme().Background
	if a, b := weight(tt, ui.Rect{X: 4, Y: 4, W: 30, H: 30}, bg), weight(tt, ui.Rect{X: 266, Y: 126, W: 30, H: 30}, bg); a <= b {
		t.Errorf("corner %d, far %d", a, b)
	}
}

func TestConicSpinTurns(t *testing.T) {
	tt := still(t, ConicSpin)
	a := tt.Image().RGBAAt(150, 20)
	tt.Advance(2500 * time.Millisecond)
	if b := tt.Image().RGBAAt(150, 20); a == b {
		t.Errorf("top stayed %v after a quarter turn", a)
	}
}

func TestPlasmaFillsCells(t *testing.T) {
	tt := still(t, Plasma)
	img := tt.Image()
	if ink(tt, ui.Rect{W: 300, H: 160}) == 0 {
		t.Fatal("plasma drew nothing")
	}
	if img.RGBAAt(10, 18) != img.RGBAAt(14, 22) {
		t.Error("one cell holds two colors")
	}
}

func TestMeshCornersDiffer(t *testing.T) {
	img := still(t, Mesh).Image()
	tl, br := img.RGBAAt(10, 10), img.RGBAAt(290, 150)
	if tl == br {
		t.Errorf("corners both %v", tl)
	}
}

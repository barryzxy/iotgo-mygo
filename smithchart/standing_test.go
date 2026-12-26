package smithchart

import (
	"image"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
)

// TestMatchedLineStandsEverywhereTheSame 匹配线为平坦驻波：无反射，
// 沿线各点电压幅度相同。
func TestMatchedLineStandsEverywhereTheSame(t *testing.T) {
	for _, d := range []float64{0, 0.1, 0.25, 0.4, 0.5, 3} {
		if v := StandingWaveAt(Gamma{}, d); !nearly(v, 1) {
			t.Errorf("a matched line stands %v of what was sent at %v wavelengths", v, d)
		}
		// 相对峰值归一化包络也为 1。
		if v := waveTall(Gamma{}, d); !nearly(v, 1) {
			t.Errorf("a matched line's wave reads %v of its own crest", v)
		}
	}
}

// TestTotalReflectionStandsAndFalls 全反射：波腹为入射两倍，波节为零；
// 波节相距四分之一波长，与探针找零点一致。
func TestTotalReflectionStandsAndFalls(t *testing.T) {
	g := Gamma{Re: 1}
	if v := StandingWaveAt(g, 0); !nearly(v, 2) {
		t.Errorf("at a short that returns everything the wave stands %v, want twice what was sent", v)
	}
	if v := StandingWaveAt(g, 0.25); !nearly(v, 0) {
		t.Errorf("a quarter of a wavelength on the wave stands %v, want nothing", v)
	}
	// 再过半波长回到波腹，之后周期重复。
	if v := StandingWaveAt(g, 0.5); !nearly(v, 2) {
		t.Errorf("half a wavelength on the wave stands %v, want back where it began", v)
	}
}

// TestStandingWaveAlongTheLineIsTheChartSaid 波腹/波节比即 VSWR，半波长一周期；
// 包络值得沿 rim 刻度展示。
func TestStandingWaveAlongTheLineIsTheChartSaid(t *testing.T) {
	for _, g := range []Gamma{Gamma{Re: 0.5}, At(math.Pi/3, 0.8), At(-2.4, 0.25), At(0.1, 0.05)} {
		// 同相处波腹，半转处波节。
		peak := StandingWaveAt(g, g.Angle()/(4*math.Pi))
		trough := StandingWaveAt(g, (g.Angle()+math.Pi)/(4*math.Pi))
		if want := g.VSWR(); math.Abs(peak/trough-want) > 1e-9*math.Max(1, want) {
			t.Errorf("%+v: the line reads %v of a ratio, the chart %v", g, peak/trough, want)
		}
		at := g.Angle() / (4 * math.Pi)
		if a, b := StandingWaveAt(g, at), StandingWaveAt(g, at+0.5); math.Abs(a-b) > 1e-9 {
			t.Errorf("%+v: the wave's period is not a half wavelength (%v against %v)", g, a, b)
		}
		// 包络相对峰值为 1，波节为 VSWR 倒数。
		if v := waveTall(g, g.Angle()/(4*math.Pi)); !nearly(v, 1) {
			t.Errorf("%+v: its own crest reads %v of itself", g, v)
		}
		if want := (1 - g.Magnitude()) / (1 + g.Magnitude()); math.Abs(waveTall(g, (g.Angle()+math.Pi)/(4*math.Pi))-want) > 1e-9 {
			t.Errorf("%+v: its node reads %v, want %v", g, waveTall(g, (g.Angle()+math.Pi)/(4*math.Pi)), want)
		}
	}
}

// TestWaveEnvelopeRunsAlongTheDiameter 沿圆盘直径采样，负载与半波长在两端；
// 曲线、填充与刻度共用同一组点。
func TestWaveEnvelopeRunsAlongTheDiameter(t *testing.T) {
	cs := waveCrests(At(math.Pi/5, 0.5), 0.25)
	if len(cs) != waveSamples {
		t.Fatalf("the envelope is sampled at %d places", len(cs))
	}
	// 负载在一端，半波长在另一端，中点亦采样。
	if !nearly(float64(cs[0].at), -1) || !nearly(float64(cs[len(cs)-1].at), 1) {
		t.Errorf("the envelope runs from %v to %v, not across the disk's diameter", cs[0].at, cs[len(cs)-1].at)
	}
	if !nearly(float64(cs[waveSamples/2].at), 0) {
		t.Errorf("the middle of the line stands at %v", cs[waveSamples/2].at)
	}
	for i := 1; i < len(cs); i++ {
		if !(cs[i].at > cs[i-1].at) {
			t.Fatalf("the samples step back at %d", i)
		}
	}
	// 半波长周期使两端幅度读法一致。
	if math.Abs(float64(cs[0].tall)-float64(cs[len(cs)-1].tall)) > 1e-3 {
		t.Errorf("the envelope ends %v off where it began, though both stand half a wavelength apart",
			float64(cs[0].tall)-float64(cs[len(cs)-1].tall))
	}
	// 幅度不超给定半径份额，波腹须达该份额。
	var hi, lo float32 = 0, 1e9
	for _, c := range cs {
		if c.tall > hi {
			hi = c.tall
		}
		if c.tall < lo {
			lo = c.tall
		}
	}
	if hi > 0.25 || hi < 0.24 {
		t.Errorf("the envelope's crest stands %v of the radius off the axis, of the 0.25 it was given", hi)
	}
	// 采样曲线反推 VSWR 应与 Chart 一致。
	if want := At(math.Pi/5, 0.5).VSWR(); math.Abs(float64(hi/lo)-want) > 0.05*want {
		t.Errorf("the sampled envelope reads %v of a ratio, the chart %v", float64(hi/lo), want)
	}
	// 匹配线为恒定高度带。
	for _, c := range waveCrests(Gamma{}, 0.25) {
		if math.Abs(float64(c.tall)-0.25) > 1e-3 {
			t.Fatalf("a matched line's envelope dips to %v off the axis", c.tall)
		}
	}
}

// TestStandingWaveIsPaintedAlongTheAxis 驻波用专色画在圆内，关于所沿轴镜像；
// 悬出圆外会被误读。
func TestStandingWaveIsPaintedAlongTheAxis(t *testing.T) {
	tt, pal, _ := chartTester(t, 320, 320, Props{
		Points: []Point{{Z: Z{R: 0.4, X: 0.8}}},
		Labels: Labels{StandingWave: true},
	})
	img := tt.Image()
	if n := painted(img, 0, 0, 320, 320, pal.Wave); n < 200 {
		t.Fatalf("the standing wave gave %d pixels, want a band across the disk", n)
	}
	above := painted(img, 0, 90, 320, 69, pal.Wave)
	below := painted(img, 0, 162, 320, 69, pal.Wave)
	if above == 0 || below < above*9/10 || above < below*9/10 {
		t.Errorf("the envelope stands %v pixels above the axis and %v below it, want the same both ways", above, below)
	}
	// 带应止于圆内，不填进 rim 空白。
	for _, c := range [][2]int{{2, 2}, {317, 2}, {2, 317}, {317, 317}} {
		if p := img.RGBAAt(c[0], c[1]); isColor(p, pal.Wave) {
			t.Errorf("the wave was painted in the box's corner at %v", c)
		}
	}
}

// waveBounds 返回 wave 色像素外接框；沿错直径则呈细长或扁宽盒。
func waveBounds(img *image.RGBA, c s.Color) (w, h int) {
	x0, y0, x1, y1 := 1<<30, 1<<30, -1, -1
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if !isColor(img.RGBAAt(x, y), c) {
				continue
			}
			x0, y0 = min(x0, x), min(y0, y)
			x1, y1 = max(x1, x), max(y1, y)
		}
	}
	return x1 - x0 + 1, y1 - y0 + 1
}

// TestATurnedChartLaysItsWaveAlongItsOwnDiameter 旋转图沿自身直径画波；
// 负载在读图端，而非窗口安放的几何轴。
func TestATurnedChartLaysItsWaveAlongItsOwnDiameter(t *testing.T) {
	props := Props{
		Points: []Point{{Z: Z{R: 0.4, X: 0.8}}},
		Labels: Labels{StandingWave: true},
	}
	tt, pal, _ := chartTester(t, 320, 320, props)
	w, h := waveBounds(tt.Image(), pal.Wave)
	if w <= h {
		t.Errorf("a straight chart's wave covers %d x %d, want a band across the disk", w, h)
	}
	// 转 90° 后带应沿竖直径，而非仍横贯窗口。
	props.Rotate = 90
	tt, pal, _ = chartTester(t, 320, 320, props)
	w, h = waveBounds(tt.Image(), pal.Wave)
	if h <= w {
		t.Errorf("a turned chart's wave covers %d x %d, want it running down its own diameter", w, h)
	}
	// 像素量相近，读数未变。
	turned := painted(tt.Image(), 0, 0, 320, 320, pal.Wave)
	props.Rotate = 0
	straight, _, _ := chartTester(t, 320, 320, props)
	if b := painted(straight.Image(), 0, 0, 320, 320, pal.Wave); turned < b*9/10 || turned > b*11/10 {
		t.Errorf("the turned chart painted %d pixels of wave against the straight one's %d", turned, b)
	}
}

// TestStandingWaveSaysNothingWithoutAReading 无有效读数则不画驻波带。
func TestStandingWaveSaysNothingWithoutAReading(t *testing.T) {
	tt, pal, _ := chartTester(t, 320, 320, Props{Labels: Labels{StandingWave: true}})
	if n := painted(tt.Image(), 0, 0, 320, 320, pal.Wave); n != 0 {
		t.Errorf("%d pixels of standing wave were painted with no measurement on the chart", n)
	}
	// 圆外点虽列出亦不算读数。
	tt, pal, _ = chartTester(t, 320, 320, Props{
		Points: []Point{{Z: Z{R: -0.5, X: 2}}},
		Labels: Labels{StandingWave: true},
	})
	if n := painted(tt.Image(), 0, 0, 320, 320, pal.Wave); n != 0 {
		t.Errorf("%d pixels of standing wave were painted of a reading off the disk", n)
	}
}

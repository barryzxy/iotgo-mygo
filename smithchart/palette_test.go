package smithchart

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// shownPalette 取当前窗口主题下的默认 Chart 配色。
// DefaultPalette(nil) 各色为零，部分填充测试无法区分保留色与无。
func shownPalette(t *testing.T) Palette {
	t.Helper()
	var pal Palette
	tt := uitest.Open(t, func() {
		pal = DefaultPalette(ui.Untrack(ui.Current().Theme))
	}, 40, 40)
	tt.Frame()
	if pal.Disk.A == 0 || pal.Text.A == 0 {
		t.Fatal("the tester's theme has no colours to fill a palette from")
	}
	return pal
}

// TestAPartialPaletteIsFilledFromTheDefault 只改一项色就只变该项；
// 未填字段应用默认，否则有色网格却无形盘面。
func TestAPartialPaletteIsFilledFromTheDefault(t *testing.T) {
	d := shownPalette(t)
	got := Palette{Ring: s.Hex("#ff0000"), Admittance: s.Hex("#00ff00")}.filled(d)
	if !colorRGBA(got.Ring, 255, 0, 0, 255) || !colorRGBA(got.Admittance, 0, 255, 0, 255) {
		t.Errorf("the two colours that were said came back as %v and %v", got.Ring, got.Admittance)
	}
	for _, w := range []struct {
		what string
		got  s.Color
		want s.Color
	}{
		{"the disk's face", got.Disk, d.Disk},
		{"the edge", got.Edge, d.Edge},
		{"the axis", got.Axis, d.Axis},
		{"the dense net", got.Fine, d.Fine},
		{"the rim's scale", got.Tick, d.Tick},
		{"the ring figures", got.Text, d.Text},
		{"the rim's figures", got.Small, d.Small},
		{"a trace", got.Trace, d.Trace},
		{"a point", got.Mark, d.Mark},
		{"the reading", got.Readout, d.Readout},
		{"the standing wave ratio", got.VSWR, d.VSWR},
		{"the Q arcs", got.Quality, d.Quality},
		{"the standing wave", got.Wave, d.Wave},
	} {
		if w.got != w.want {
			t.Errorf("a palette that said nothing about %v paints it %v instead of %v", w.what, w.got, w.want)
		}
	}
	// 线型为零则用角色默认；VSWR 环本就一直虚线。
	if got.VSWRStyle != d.VSWRStyle || got.AdmittanceStyle != d.AdmittanceStyle ||
		got.QualityStyle != d.QualityStyle {
		t.Errorf("a palette that said no style strokes them %v, %v and %v, want the defaults %v, %v and %v",
			got.VSWRStyle, got.AdmittanceStyle, got.QualityStyle, d.VSWRStyle, d.AdmittanceStyle, d.QualityStyle)
	}
	// 显式线型须在 filled 后仍保留。
	solid := Palette{VSWRStyle: StyleSolid, QualityStyle: StyleDotted}.filled(d)
	if solid.VSWRStyle != StyleSolid || solid.QualityStyle != StyleDotted {
		t.Errorf("the styles that were said came back as %v and %v", solid.VSWRStyle, solid.QualityStyle)
	}
	// 非满 alpha 为显式指定，须原样保留。
	faint := Palette{Fine: d.Fine.Alpha(0.3)}.filled(d)
	if faint.Fine != d.Fine.Alpha(0.3) {
		t.Errorf("a dense net laid at 30 percent came back as %v", faint.Fine)
	}
}

// TestAPartialPaletteStillDrawsAWholeChart filled 须落到像素：面与未改数字仍要画出。
func TestAPartialPaletteStillDrawsAWholeChart(t *testing.T) {
	var theme Palette
	given := Palette{Ring: s.Hex("#ff0000"), Admittance: s.Hex("#00ff00")}
	tt := uitest.Open(t, func() {
		theme = DefaultPalette(ui.Untrack(ui.Current().Theme))
		Chart(Props{
			Label:   "Feeder",
			Grid:    Grid{Density: DensityCoarse, Admittance: true, AdmittanceDensity: DensityCoarse},
			Labels:  Labels{Resistance: true, Reactance: true, Conductance: true},
			Points:  []Point{{Z: Z{R: 1, X: 1}, Name: "Load", VSWR: true}},
			Traces:  []Trace{{Points: []Z{{R: 2, X: 1}, {R: 0.5, X: -1}}}},
			Palette: &given,
		})
	}, 320, 320)
	tt.Frame()
	img := tt.Image()
	if n := painted(img, 0, 0, 320, 320, theme.Disk); n < 60000 {
		t.Errorf("a palette that named only its nets painted %d pixels of the face it is drawn on", n)
	}
	if n := painted(img, 0, 0, 320, 320, given.Ring); n == 0 {
		t.Error("the impedance net was not drawn in the colour it was given")
	}
	if n := painted(img, 0, 0, 320, 320, given.Admittance); n == 0 {
		t.Error("the admittance net was not drawn in the colour it was given")
	}
	// 网区不应残留主题网格色，似第三条曲线族。
	if n := painted(img, 90, 90, 140, 140, theme.Ring); n != 0 {
		t.Errorf("%d pixels of the theme's grid outlived the colour that replaced it", n)
	}
	if n := painted(img, 0, 0, 320, 320, theme.Text); n == 0 {
		t.Error("the figures a partial palette said nothing about were not drawn at all")
	}
	quiet(t, tt)

}

// TestTheSecondNetKeepsTheStrokeItWasGiven 未设 AdmittanceWidth 时两网同用 RingWidth；
// 设了则第二网按印刷图习惯更细。
func TestTheSecondNetKeepsTheStrokeItWasGiven(t *testing.T) {
	// 两网分两张图计数，交叉处同色像素不叠加。
	counts := func(width float32) (ring, adm int) {
		pal := flatPalette()
		pal.RingWidth = 1
		pal.AdmittanceWidth = width
		one, _, _ := chartTester(t, 320, 320, Props{
			Palette: &pal,
			Grid:    Grid{Density: DensityCoarse},
		})
		ring = painted(one.Image(), 0, 0, 320, 320, pal.Ring)
		two, _, _ := chartTester(t, 320, 320, Props{
			Palette: &pal,
			Grid:    Grid{Density: DensityOff, Admittance: true, AdmittanceDensity: DensityCoarse},
		})
		adm = painted(two.Image(), 0, 0, 320, 320, pal.Admittance)
		return ring, adm
	}
	// 未声明第二线宽时两网像素量应相近。
	sameRing, sameAdm := counts(0)
	if sameAdm*95/100 > sameRing || sameAdm*105/100 < sameRing {
		t.Errorf("with no second stroke said the nets painted %d and %d pixels, want one stroke for both",
			sameRing, sameAdm)
	}
	fatRing, fatAdm := counts(4)
	if fatRing*95/100 > sameRing || fatRing*105/100 < sameRing {
		t.Errorf("a second net asked to be bold moved the first's pixels to %d from %d", fatRing, sameRing)
	}
	if fatAdm <= sameAdm*3/2 {
		t.Errorf("a second net asked for 4 DIP painted %d pixels against %d at one, so the width went unread",
			fatAdm, sameAdm)
	}
	// 半 DIP 专属于第二网，第一网宽度不变。
	fineRing, fineAdm := counts(0.5)
	if fineRing*95/100 > sameRing || fineRing*105/100 < sameRing {
		t.Errorf("a second net given its own width moved the first's pixels to %d from %d", fineRing, sameRing)
	}
	if fineAdm >= sameAdm*3/4 {
		t.Errorf("the second net stroked at half a DIP still painted %d of the %d pixels it does at one",
			fineAdm, sameAdm)
	}
}

// TestADrawnPaletteIsTheOneTheChartPaints 图例须展示 Chart 实绘 Palette；
// Drawn 用主题填满，含线型，避免与画面不一致。
func TestADrawnPaletteIsTheOneTheChartPaints(t *testing.T) {
	var th *ui.Theme
	var d Palette
	tt := uitest.Open(t, func() {
		theme := *ui.Untrack(ui.Current().Theme)
		th, d = &theme, DefaultPalette(&theme)
	}, 40, 40)
	tt.Frame()
	if d.Disk.A == 0 || d.Trace.A == 0 {
		t.Fatal("the tester's theme has no colours to draw with")
	}
	if got := (Palette{}).Drawn(th); got != d {
		t.Errorf("a palette that said nothing drew as %+v, want the theme's own %+v", got, d)
	}
	given := Palette{Ring: s.Hex("#ff0000"), QualityStyle: StyleDotted}.Drawn(th)
	if !colorRGBA(given.Ring, 255, 0, 0, 255) || given.QualityStyle != StyleDotted {
		t.Errorf("what the caller said did not reach the drawn look: %+v", given)
	}
	if given.Disk != d.Disk || given.VSWRStyle != d.VSWRStyle {
		t.Errorf("a drawn palette moved what nobody named: %+v against %+v", given, d)
	}
	quiet(t, tt)

}

package smithchart

import (
	"math"
	"testing"
)

// TestGammaPinsThePointsAChartIsKnownBy 图上读数皆经此映射，
// 锚点取印刷图可核对之处，而非公式任意值。
func TestGammaPinsThePointsAChartIsKnownBy(t *testing.T) {
	for _, tc := range []struct {
		z        Z
		g        Gamma
		inside   bool
		vswr     float64
		reactive bool
	}{
		// 匹配负载无反射，尺度任意。
		{z: Z{R: 1}, g: Gamma{}, inside: true, vswr: 1},
		// 短路在左缘，开路在右。
		{z: Z{R: 0}, g: Gamma{Re: -1}, inside: true, vswr: math.Inf(1)},
		{z: Z{X: 1}, g: Gamma{Im: 1}, inside: true, vswr: math.Inf(1), reactive: true},
		// 三倍参考阻反射波三分之一，VSWR 为 3；纯阻时比值即阻值。
		{z: Z{R: 3}, g: Gamma{Re: 0.5}, inside: true, vswr: 3},
		// 感抗在上、容抗在下，虚部符号不可丢。
		{z: Z{R: 2, X: 1}, g: Gamma{Re: 0.4, Im: 0.2}, inside: true, vswr: 2.618033988749895},
		{z: Z{R: 2, X: -1}, g: Gamma{Re: 0.4, Im: -0.2}, inside: true, vswr: 2.618033988749895},
		// 负阻在圆外且保持在外。
		{z: Z{R: -0.5, X: 1}, g: Gamma{Re: 0.2, Im: 1.6}},
	} {
		got := FromZ(tc.z)
		if !nearly(got.Re, tc.g.Re) || !nearly(got.Im, tc.g.Im) {
			t.Errorf("FromZ(%v) = %v%v, want %v%v", tc.z, got.Re, got.Im, tc.g.Re, tc.g.Im)
			continue
		}
		if got.Inside() != tc.inside {
			t.Errorf("FromZ(%v) says Inside is %v", tc.z, tc.inside)
		}
		if back := got.Z(); !nearly(back.R, tc.z.R) || !nearly(back.X, tc.z.X) {
			t.Errorf("%v read back as %v", tc.z, back)
		}
		if !tc.inside {
			continue
		}
		if v := got.VSWR(); !nearly(v, tc.vswr) {
			t.Errorf("%v stands a wave ratio of %v, want %v", tc.z, v, tc.vswr)
		}
		if tc.reactive {
			// 图上缘阻为零，读数为所测电抗。
			if z := got.Z(); !nearly(z.R, 0) || !nearly(z.X, tc.z.X) {
				t.Errorf("the edge above the axis reads %v", z)
			}
		}
	}
}

// TestWavelengthScaleTurnsThePlaneAsALineDoes 线回退四分之一波长相当于平面半转，
// 即外圈刻度含义：短路退四分之一波即开路。
func TestWavelengthScaleTurnsThePlaneAsALineDoes(t *testing.T) {
	short := FromZ(Z{R: 0})
	if got := WavelengthsToGenerator(short); !nearly(got, 0) {
		t.Errorf("the short circuit reads %v wavelengths toward the generator", got)
	}
	// 每退四分之一波长，相位减相应量。
	quarter := At(short.Angle()-math.Pi/2*2, short.Magnitude())
	if got := WavelengthsToGenerator(quarter); !nearly(got, 0.25) {
		t.Errorf("a quarter wave on, %v", got)
	}
	if !nearly(quarter.Re, 1) {
		t.Fatalf("a quarter wave past a short is %v, not the open circuit", quarter)
	}
	// 同圈另一列刻度，反向读数。
	if got := WavelengthsToLoad(short); !nearly(got, 0) {
		t.Errorf("the short circuit reads %v wavelengths toward the load", got)
	}
	top := At(math.Pi/2, 1)
	if got := WavelengthsToGenerator(top); !nearly(got, 0.125) {
		t.Errorf("the top of the chart is %v wavelengths toward the generator, want an eighth", got)
	}
	if got := WavelengthsToLoad(top); !nearly(got, 0.375) {
		t.Errorf("the top of the chart is %v toward the load, want three eighths", got)
	}
	// 半波长为一周期，刻度回到起点而非延伸。
	for _, w := range []float64{0, 0.13, 0.37, 0.499} {
		g := At(math.Pi-4*math.Pi*w, 1)
		if got := WavelengthsToGenerator(g); !nearly(got, w) {
			t.Errorf("a mark at %v wavelengths is read back as %v", w, got)
		}
	}
}

// TestReflectionFiguresComeOutOfTheSamePlace 回波损耗与相位角从同一点读出。
func TestReflectionFiguresComeOutOfTheSamePlace(t *testing.T) {
	g := At(math.Pi/6, 0.31622776601683794)
	if got := g.ReturnLossDB(); math.Abs(got-10) > 0.01 {
		t.Errorf("a reflection of a third of the wave returns %v dB, want 10", got)
	}
	if got := g.Angle(); math.Abs(got-math.Pi/6) > 1e-9 {
		t.Errorf("the point at pi/6 came back at %v", got)
	}
	// 中心匹配，无独立相位可读。
	if got := (Gamma{}).Angle(); got != 0 {
		t.Errorf("the centre reads a phase of %v", got)
	}
	if got := (Gamma{}).ReturnLossDB(); !math.IsInf(got, 1) {
		t.Errorf("a matched load returns %v dB", got)
	}
}

// TestFiguresSayNothingOfASignTheyRoundedAway 过小读数不写符号，避免轴上显负零。
func TestFiguresSayNothingOfASignTheyRoundedAway(t *testing.T) {
	for _, tc := range []struct {
		z    Z
		want string
	}{
		{Z{R: -0.001}, "0.00 + j0.00"},
		{Z{R: 1.92, X: -0.34}, "1.92 − j0.34"},
		{Z{R: 1.92, X: 0.34}, "1.92 + j0.34"},
		{Z{R: 1}, "1.00 + j0.00"},
	} {
		if got := FormatZ(tc.z); got != tc.want {
			t.Errorf("FormatZ(%v) = %q, want %q", tc.z, got, tc.want)
		}
	}
	// 圆右缘无阻，标为开路而非误导数字。
	if got := FormatZ(Gamma{Re: 1}.Z()); got != infinity {
		t.Errorf("the open circuit reads %q", got)
	}
}

// TestFormatOhmsAndInstrumentFigures 物理欧姆与仪表数字共用减号与无穷字形。
func TestFormatOhmsAndInstrumentFigures(t *testing.T) {
	z := Z{R: 1.5, X: -0.25}
	if got := FormatZOhms(z, 50); got != "75.00 − j12.50 Ω" {
		t.Errorf("FormatZOhms = %q", got)
	}
	g := FromZ(Z{R: 3})
	if got := FormatVSWR(g); got != "3.00" {
		t.Errorf("FormatVSWR = %q", got)
	}
	if got := FormatReturnLoss(g); got != "6.0 dB" {
		t.Errorf("FormatReturnLoss = %q", got)
	}
	if got := FormatReferenceZ0(50); got != "Z\u2080 = 50 \u03a9" {
		t.Errorf("FormatReferenceZ0 = %q", got)
	}
}

// nearly 仅在会暴露差异处比较：无穷等于自身，其余差千分之一内视为相等。
func nearly(a, b float64) bool {
	if math.IsInf(a, 1) || math.IsInf(b, 1) {
		return a == b
	}
	if math.IsNaN(a) || math.IsNaN(b) {
		return math.IsNaN(a) && math.IsNaN(b)
	}
	return math.Abs(a-b) < 1e-6
}

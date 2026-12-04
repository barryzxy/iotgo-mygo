package chart

import (
	"math"
	"testing"
)

func almost(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestExtent(t *testing.T) {
	lo, hi := extent([]float64{3, 1, 2})
	if lo != 1 || hi != 3 {
		t.Errorf("extent = %v,%v want 1,3", lo, hi)
	}
	// 忽略 NaN/Inf。
	lo, hi = extent([]float64{math.NaN(), 5, math.Inf(1), -2})
	if lo != -2 || hi != 5 {
		t.Errorf("extent with non-finite = %v,%v want -2,5", lo, hi)
	}
	// 空回退 [0,1]。
	if lo, hi = extent(nil); lo != 0 || hi != 1 {
		t.Errorf("empty extent = %v,%v want 0,1", lo, hi)
	}
	// 常数序列撑开。
	lo, hi = extent([]float64{4, 4, 4})
	if !(lo < 4 && hi > 4) {
		t.Errorf("constant extent = %v,%v want brackets around 4", lo, hi)
	}
	// 全零。
	if lo, hi = extent([]float64{0, 0}); lo != 0 || hi != 1 {
		t.Errorf("zero extent = %v,%v want 0,1", lo, hi)
	}
}

func TestUnionExtent(t *testing.T) {
	s := []Series{{Ys: []float64{0, 10}}, {Ys: []float64{-5, 3}}}
	lo, hi := unionExtent(s)
	if lo != -5 || hi != 10 {
		t.Errorf("unionExtent = %v,%v want -5,10", lo, hi)
	}
	if lo, hi = unionExtent(nil); lo != 0 || hi != 1 {
		t.Errorf("empty unionExtent = %v,%v want 0,1", lo, hi)
	}
}

func TestXExtent(t *testing.T) {
	// 无 Xs：按点数 0..n-1。
	lo, hi := xExtent([]Series{{Ys: []float64{1, 2, 3, 4}}})
	if lo != 0 || hi != 3 {
		t.Errorf("index xExtent = %v,%v want 0,3", lo, hi)
	}
	// 显式 Xs。
	lo, hi = xExtent([]Series{{Xs: []float64{2, 8, 5}}})
	if lo != 2 || hi != 8 {
		t.Errorf("explicit xExtent = %v,%v want 2,8", lo, hi)
	}
	// 单点：撑开。
	lo, hi = xExtent([]Series{{Xs: []float64{7, 7}}})
	if !(lo < 7 && hi > 7) {
		t.Errorf("single xExtent = %v,%v want bracket", lo, hi)
	}
}

func TestXsOf(t *testing.T) {
	if got := xsOf(Series{Xs: []float64{9, 9}}); len(got) != 2 || got[0] != 9 {
		t.Errorf("xsOf explicit = %v", got)
	}
	got := xsOf(Series{Ys: []float64{1, 2, 3}})
	if len(got) != 3 || got[0] != 0 || got[2] != 2 {
		t.Errorf("xsOf index = %v want [0 1 2]", got)
	}
}

func TestFracMapping(t *testing.T) {
	yf := fracYs([]float64{0, 50, 100}, 0, 100)
	if len(yf) != 3 || !almost(float64(yf[0]), 0) || !almost(float64(yf[2]), 1) {
		t.Errorf("fracYs endpoints = %v want 0..1", yf)
	}
	if !almost(float64(yf[1]), 0.5) {
		t.Errorf("fracYs mid = %v want 0.5", yf[1])
	}
	// NaN 保留。
	if !math.IsNaN(float64(fracYs([]float64{math.NaN()}, 0, 1)[0])) {
		t.Error("fracYs should keep NaN")
	}
	xf := fracXs([]float64{10, 20}, 10, 20)
	if !almost(float64(xf[0]), 0) || !almost(float64(xf[1]), 1) {
		t.Errorf("fracXs = %v want 0,1", xf)
	}
}

func TestDomainOf(t *testing.T) {
	ov := [2]float64{-1, 2}
	if lo, hi := domainOf(&ov, 100, 200); lo != -1 || hi != 2 {
		t.Errorf("override domain = %v,%v want -1,2", lo, hi)
	}
	if lo, hi := domainOf(nil, 3, 4); lo != 3 || hi != 4 {
		t.Errorf("auto domain = %v,%v want 3,4", lo, hi)
	}
}

func TestFmtNum(t *testing.T) {
	if fmtNum(42) != "42" {
		t.Errorf("fmtNum int = %q", fmtNum(42))
	}
	if fmtNum(3.14159) != "3.14" {
		t.Errorf("fmtNum float = %q", fmtNum(3.14159))
	}
	if fmtNum(math.NaN()) != "–" {
		t.Errorf("fmtNum NaN = %q", fmtNum(math.NaN()))
	}
}

func TestBarWidth(t *testing.T) {
	if w := barWidth(0, 0); w != 8 {
		t.Errorf("barWidth degenerate = %v want 8", w)
	}
	if w := barWidth(300, 10); w < 2 || w > 48 {
		t.Errorf("barWidth out of clamp: %v", w)
	}
	// 点多时更窄，点少时更宽（钳在 [2,48]）。
	if barWidth(300, 100) >= barWidth(300, 5) {
		t.Error("more points should not be wider")
	}
}

func TestClamp01(t *testing.T) {
	if clamp01(-1) != 0 || clamp01(2) != 1 || clamp01(0.5) != 0.5 {
		t.Error("clamp01 wrong")
	}
}

func TestAxisAngle(t *testing.T) {
	// n=4 时四轴应分别在 0, PI/2, PI, 3PI/2。
	for i, want := range []float64{0, math.Pi / 2, math.Pi, 3 * math.Pi / 2} {
		if !almost(axisAngle(i, 4), want) {
			t.Errorf("axisAngle(%d,4) = %v want %v", i, axisAngle(i, 4), want)
		}
	}
}

func TestDownsample(t *testing.T) {
	// 构造 1000 点正弦；pixelWidth=50 时输出应 <=100 且保留极值范围。
	n := 1000
	xs := make([]float32, n)
	ys := make([]float32, n)
	minY, maxY := float32(math.Inf(1)), float32(math.Inf(-1))
	for i := 0; i < n; i++ {
		xs[i] = float32(i) / float32(n-1) // 原生 MinMax 要求 xs 为 0..1 升序分数
		ys[i] = float32(math.Sin(float64(i) * 0.1))
		if ys[i] < minY {
			minY = ys[i]
		}
		if ys[i] > maxY {
			maxY = ys[i]
		}
	}
	ox, oy := Downsample(xs, ys, 50)
	if len(ox) > 2*50+2 || len(oy) > 2*50+2 {
		t.Errorf("downsample len = %d,%d want <=102", len(ox), len(oy))
	}
	if len(ox) >= n {
		t.Errorf("downsample should reduce points, got %d of %d", len(ox), n)
	}
	if len(ox) != len(oy) {
		t.Errorf("x/y length mismatch %d vs %d", len(ox), len(oy))
	}
	gotMin, gotMax := float32(math.Inf(1)), float32(math.Inf(-1))
	for _, v := range oy {
		gotMin = float32(math.Min(float64(gotMin), float64(v)))
		gotMax = float32(math.Max(float64(gotMax), float64(v)))
	}
	if !almost(float64(gotMin), float64(minY)) || !almost(float64(gotMax), float64(maxY)) {
		t.Errorf("extrema lost: got [%v,%v] want [%v,%v]", gotMin, gotMax, minY, maxY)
	}
	// pixelWidth<=0 原样返回。
	rx, ry := Downsample(xs, ys, 0)
	if len(rx) != n || len(ry) != n {
		t.Errorf("pixelWidth=0 should passthrough, got %d", len(rx))
	}
	// 小于阈值不降采样。
	sX := []float32{0, 1, 2}
	sY := []float32{5, 6, 7}
	px, py := Downsample(sX, sY, 50)
	if len(px) != 3 || py[0] != 5 {
		t.Errorf("small input should passthrough, got %v,%v", px, py)
	}
}

func TestStateHidden(t *testing.T) {
	var nilState *State
	if nilState.isHidden(3) {
		t.Error("nil state should not hide")
	}
	st := NewState()
	if st.Selected != -1 {
		t.Errorf("NewState selected = %v want -1", st.Selected)
	}
	st.Hidden[2] = true
	if !st.isHidden(2) || st.isHidden(1) {
		t.Error("isHidden mismatch")
	}
}

package smithchart

import (
	"testing"
)

// TestFineLaddersTableRealRings 密网按值阶梯绘制，非命名网格的少数环；
// 每档须为可画曲线，无环映射会导致 NaN 拖累整网。
func TestFineLaddersTableRealRings(t *testing.T) {
	res, react := FineResistance(), FineReactance()
	// 明显密于命名网格，此即密网用意。
	if len(res) < 40 {
		t.Errorf("the resistance ladder carries %d rings, want a printed chart's crowding", len(res))
	}
	if len(react) < 60 {
		t.Errorf("the reactance ladder carries %d arcs, want a printed chart's crowding", len(react))
	}
	for _, v := range res {
		if _, ok := ResistanceRing(v); !ok {
			t.Errorf("a resistance of %v rings no curve", v)
		}
	}
	for _, v := range react {
		if _, ok := ReactanceRing(v); !ok {
			t.Errorf("a reactance of %v is no arc", v)
		}
	}
	// 递增、不重复、成对镜像：感抗与对应容抗须同绘，否则轴成未声明边界。
	for i := 1; i < len(res); i++ {
		if res[i] <= res[i-1] {
			t.Errorf("the resistance ladder runs %v after %v", res[i], res[i-1])
		}
	}
	seen := map[float64]bool{}
	for _, v := range react {
		seen[v] = true
	}
	for _, v := range react {
		if v == 0 {
			t.Error("the ladder tables the axis as an arc")
		}
		if !seen[-v] {
			t.Errorf("a reactance of %v is mirrored by none", v)
		}
	}
	// 调用方会要的值均在表中：读至十分位与常用整数。
	for _, v := range []float64{0.05, 0.1, 0.2, 0.3, 0.5, 0.7, 1, 1.5, 2, 3, 5, 10, 20, 50} {
		if !has(res, v) {
			t.Errorf("the resistance ladder drops %v", v)
		}
	}
	for _, v := range []float64{0.05, 0.1, 0.2, 0.3, 0.5, 0.7, 1, 1.5, 2, 3, 5, 10} {
		if !has(react, v) || !has(react, -v) {
			t.Errorf("the reactance ladder drops ±%v", v)
		}
	}
}

// has 判断阶梯是否含该值。
func has(set []float64, v float64) bool {
	for _, got := range set {
		if got == v {
			return true
		}
	}
	return false
}

// TestFineGridIsDrawnUnderTheChartAndNotPastIt 密网为最静底层：在网格下、圆内、按需显示。
func TestFineGridIsDrawnUnderTheChartAndNotPastIt(t *testing.T) {
	off, pal, _ := chartTester(t, 320, 320, Props{})
	if n := painted(off.Image(), 0, 0, 320, 320, pal.Fine); n != 0 {
		t.Errorf("a chart that asked for no dense net painted %d pixels of one", n)
	}
	tt, pal, _ := chartTester(t, 320, 320, Props{Labels: Labels{FineGrid: true}})
	img := tt.Image()
	if n := painted(img, 60, 60, 200, 200, pal.Fine); n == 0 {
		t.Error("the dense net left nothing between the rings it is drawn under")
	}
	// 缘外无读数；曲线伸出会被当成圆边。
	for _, c := range [][4]int{{0, 0, 40, 40}, {280, 0, 40, 40}, {0, 280, 40, 40}, {280, 280, 40, 40}} {
		if n := painted(img, c[0], c[1], c[2], c[3], pal.Fine); n > 0 {
			t.Errorf("%d pixels of the dense net were painted in the corner at %v", n, c)
		}
	}
}

// TestThinningCutsLinesOutOfThePaintedNet 开关须传到绘制器：开启则稀化阶梯，中心仍有线非空盘。
func TestThinningCutsLinesOutOfThePaintedNet(t *testing.T) {
	props := Props{Labels: Labels{FineGrid: true}}
	full, pal, _ := chartTester(t, 320, 320, props)
	thin, _, _ := chartTester(t, 320, 320, Props{
		Labels: props.Labels,
		Grid:   Grid{Thin: true},
	})
	before, after := painted(full.Image(), 0, 0, 320, 320, pal.Fine), painted(thin.Image(), 0, 0, 320, 320, pal.Fine)
	if after >= before {
		t.Errorf("thinning left %d pixels of the dense net against %d, so it cut no line", after, before)
	}
	if n := painted(thin.Image(), 120, 120, 80, 80, pal.Fine); n == 0 {
		t.Error("a thinned dense net painted nothing about the centre, which is not crowded")
	}
}

package smithchart

import (
	"math"
	"os"
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestAdmittanceNetIsTheImpedanceOneTurnedOver 导纳网为阻抗网半转，专用色区分并联读法。
func TestAdmittanceNetIsTheImpedanceOneTurnedOver(t *testing.T) {
	off, pal, _ := chartTester(t, 320, 320, Props{
		Grid: Grid{Density: DensityCoarse},
	})
	if n := painted(off.Image(), 0, 0, 320, 320, pal.Admittance); n != 0 {
		t.Errorf("%d pixels of the second net were painted while it was off", n)
	}
	// 两阶梯分两张图计数，避免交叉处像素只属第二网。
	series, pal, _ := chartTester(t, 320, 320, Props{Grid: Grid{Density: DensityCoarse}})
	rings := painted(series.Image(), 0, 0, 320, 320, pal.Ring)
	only, pal, _ := chartTester(t, 320, 320, Props{
		Grid: Grid{Density: DensityOff, Admittance: true, AdmittanceDensity: DensityCoarse},
	})
	img := only.Image()
	if n := painted(img, 0, 0, 320, 320, pal.Ring); n != 0 {
		t.Errorf("%d pixels of the impedance net were painted where only the second one was asked for", n)
	}
	if n := painted(img, 0, 0, 320, 320, pal.Admittance); n < rings*95/100 || n > rings*105/100 {
		t.Errorf("the second net painted %d pixels against the first's %d, at the same ladder", n, rings)
	}
	// 同开时各网占半盘：r=1 环与 g=1 曲线相对中心对称。
	both, pal, _ := chartTester(t, 320, 320, Props{
		Grid: Grid{Resistance: []float64{1}, Reactance: []float64{},
			Admittance: true, AdmittanceDensity: DensityCoarse},
	})
	img = both.Image()
	if n := painted(img, 220, 60, 40, 40, pal.Ring); n == 0 {
		t.Error("the impedance net moved when the second one was switched on")
	}
	if n := painted(img, 60, 60, 40, 40, pal.Admittance); n == 0 {
		t.Error("the conductance net is not the impedance one a half turn round")
	}
	// 第二网数字用专色且仅在有网时绘制。
	net, pal, _ := chartTester(t, 320, 320, Props{
		Grid:   Grid{Density: DensityCoarse, Admittance: true, AdmittanceDensity: DensityCoarse},
		Labels: Labels{Conductance: true, Susceptance: true},
	})
	if painted(net.Image(), 0, 0, 320, 320, pal.Admittance) <= rings {
		t.Error("the second net's figures were not painted in its own colour")
	}
	solo, pal, _ := chartTester(t, 320, 320, Props{
		Grid:   Grid{Density: DensityCoarse},
		Labels: Labels{Conductance: true, Susceptance: true},
	})
	if n := painted(solo.Image(), 0, 0, 320, 320, pal.Admittance); n != 0 {
		t.Errorf("%d pixels of conductance figures were painted over a chart with no conductance net", n)
	}
}

// TestAdmittanceFamiliesAreDrawnOneAtATime 导纳环/弧可分绘，须分图计数像素。
func TestAdmittanceFamiliesAreDrawnOneAtATime(t *testing.T) {
	asked := func(empty string) int {
		g := Grid{Density: DensityOff, Admittance: true, AdmittanceDensity: DensityCoarse}
		switch empty {
		case "arcs":
			g.Susceptance = []float64{}
		case "rings":
			g.Conductance = []float64{}
		}
		ch, pal, _ := chartTester(t, 320, 320, Props{Grid: g})
		return painted(ch.Image(), 0, 0, 320, 320, pal.Admittance)
	}
	whole, rings, arcs := asked(""), asked("arcs"), asked("rings")
	if rings >= whole {
		t.Errorf("emptying the arcs left the net whole: %d of %d pixels", rings, whole)
	}
	if arcs >= whole {
		t.Errorf("emptying the rings left the net whole: %d of %d pixels", arcs, whole)
	}
	// 每半仍须成族，空列表不能误判为关网仍过检。
	if rings < whole/5 || arcs < whole/5 {
		t.Errorf("one family is a sliver of the net: rings %d, arcs %d, whole %d", rings, arcs, whole)
	}
}

// TestQualityArcsStandOnBothSidesOfTheAxis Q 弧族：|X|/R 恒定，过短路开路，轴上下对称。
func TestQualityArcsStandOnBothSidesOfTheAxis(t *testing.T) {
	bare := Grid{Resistance: []float64{}, Reactance: []float64{}}
	plain, pal, _ := chartTester(t, 320, 320, Props{Grid: bare})
	if n := painted(plain.Image(), 0, 0, 320, 320, pal.Quality); n != 0 {
		t.Errorf("%d pixels of the Q arcs were painted while they were off", n)
	}
	q, pal, _ := chartTester(t, 320, 320, Props{Grid: bare, Labels: Labels{Quality: true}})
	img := q.Image()
	if n := painted(img, 0, 0, 320, 320, pal.Quality); n < 500 {
		t.Errorf("the Q arcs gave %d pixels, want a family of them across the disk", n)
	}
	// 每条 Q 弧必触轴两端（短路/开路）。
	if n := painted(img, 2, 140, 20, 40, pal.Quality); n == 0 {
		t.Error("no Q arc reached the short circuit")
	}
	if n := painted(img, 300, 140, 20, 40, pal.Quality); n == 0 {
		t.Error("no Q arc reached the open circuit")
	}
	// 下半为上半轴对称；数字只标弧顶，故只数上半像素。
	up := painted(img, 40, 40, 240, 115, pal.Quality)
	down := painted(img, 40, 165, 240, 115, pal.Quality)
	if down < up*90/100 || down > up*110/100 {
		t.Errorf("the Q arcs painted %d pixels under the axis against %d above it", down, up)
	}
}

// TestCoordinateLinesAreDrawnEachOnItsOwn 轴线与正交线各按需单独绘制。
func TestCoordinateLinesAreDrawnEachOnItsOwn(t *testing.T) {
	bare := Grid{Resistance: []float64{}, Reactance: []float64{}}
	axis, pal, _ := chartTester(t, 320, 320, Props{Grid: bare, Labels: Labels{Axis: true}})
	img := axis.Image()
	// 320 盒内 r=160 圆，轴横贯中部且仅轴色。
	if n := painted(img, 40, 157, 240, 6, pal.Axis); n < 200 {
		t.Errorf("the axis gave %d pixels across the disk, want the line the grid is read against", n)
	}
	if n := painted(img, 157, 20, 6, 120, pal.Axis); n != 0 {
		t.Errorf("%d pixels of the other coordinate line were painted for the axis alone", n)
	}
	cross, pal, _ := chartTester(t, 320, 320, Props{Grid: bare, Labels: Labels{Coordinates: true}})
	img = cross.Image()
	if n := painted(img, 157, 40, 6, 240, pal.Axis); n < 200 {
		t.Errorf("the coordinate line square across the axis gave %d pixels", n)
	}
	if n := painted(img, 20, 157, 120, 6, pal.Axis); n != 0 {
		t.Errorf("%d pixels of the axis were painted for the coordinate line alone", n)
	}
	// 都不要则保留网格、不画辅助线。
	plain, pal, _ := chartTester(t, 320, 320, Props{Grid: bare})
	if n := painted(plain.Image(), 0, 0, 320, 320, pal.Axis); n != 0 {
		t.Errorf("%d pixels of coordinate lines were painted on a chart that asked for none", n)
	}
}

// TestScaleShrinksTheDiskAndNotTheReading Scale 缩小绘制，读数仍按物理阻抗。
func TestScaleShrinksTheDiskAndNotTheReading(t *testing.T) {
	var view View
	tt, pal, got := chartTester(t, 320, 320, Props{View: &view, Scale: 0.5, Label: "Feeder"})
	img := tt.Image()
	// 半尺寸盘面止于全尺寸 r=5 附近，远处应为未画面非缘色。
	if n := painted(img, 200, 156, 40, 8, pal.Disk); n == 0 {
		t.Error("a chart asked for half its box left its own disk unpainted")
	}
	if n := painted(img, 250, 156, 40, 8, pal.Disk); n != 0 {
		t.Errorf("%d pixels of the disk's face reached where a full-size disk is", n)
	}
	// 缩盘后径向 1/4 处读 R≈3，点击应一致。
	tt.MoveTo(ui.Point{X: 200, Y: 160})
	tt.Frame()
	if !view.Shown || math.Abs(view.Picked.R-3) > 0.05 {
		t.Errorf("200,160 on a half-size chart reads %v, want the 3 painted there", view.Picked)
	}
	tt.ClickAt(ui.Point{X: 200, Y: 160})
	tt.Frame()
	if p := got(); len(p) != 1 || math.Abs(p[0].R-3) > 0.05 {
		t.Errorf("letting go on a shrunk chart told the app %v", got())
	}
	// 同像素全尺寸图读数不同，证明非仅缩像素。
	var full View
	tt, pal, _ = chartTester(t, 320, 320, Props{View: &full, Label: "Feeder"})
	img = tt.Image()
	// 全尺寸盘应覆盖缩盘放弃的外带。
	if n := painted(img, 250, 156, 40, 8, pal.Disk); n == 0 {
		t.Error("a full-size chart's disk does not reach where its own face is")
	}
	tt.MoveTo(ui.Point{X: 200, Y: 160})
	tt.Frame()
	if math.Abs(full.Picked.R-1.667) > 0.02 {
		t.Errorf("200,160 reads %v on a full-size chart, want what its own edge says", full.Picked)
	}
}

// TestZoomedChartKeepsItsPaintInsideItsBox 放大绘制须自裁到盒内，不越界污染邻件。
func TestZoomedChartKeepsItsPaintInsideItsBox(t *testing.T) {
	pal := flatPalette()
	// 不设 rim 留小边，靠面色检外溢而非白边。
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(50)).Children(func() {
			ui.Box().Style(s.Width(200), s.Height(200)).Children(func() {
				Chart(Props{
					Scale:   2,
					Labels:  Labels{Resistance: true, Reactance: true},
					Palette: &pal,
					Label:   "Feeder",
				})
			})
		})
	}, 300, 300)
	tt.Frame()
	img := tt.Image()
	if n := painted(img, 50, 50, 200, 200, pal.Disk); n < 30000 {
		t.Fatalf("the zoomed chart painted only %d pixels of its own face in the box", n)
	}
	for _, band := range []struct {
		name       string
		x, y, w, h int
	}{
		{"above", 0, 0, 300, 50},
		{"below", 0, 250, 300, 50},
		{"left", 0, 50, 50, 200},
		{"right", 250, 50, 50, 200},
	} {
		for _, what := range []struct {
			say string
			c   s.Color
		}{
			{"the disk's face", pal.Disk},
			{"a ring", pal.Ring},
			{"a ring's figure", pal.Text},
		} {
			if n := painted(img, band.x, band.y, band.w, band.h, what.c); n != 0 {
				t.Errorf("%d pixels of %s were painted %s the chart's box", n, what.say, band.name)
			}
		}
	}
	quiet(t, tt)

}

// TestChartPictureOfEveryOption 全套选项目检图；MM_FRAMES 为目录，不断言像素。
func TestChartPictureOfEveryOption(t *testing.T) {
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip("set MM_FRAMES to write a smithchart options picture")
	}
	labels := Labels{
		Rings: true, RimLoad: true, RimDegrees: true,
		Resistance: true, Reactance: true, Conductance: true, Susceptance: true,
		Axis: true, Coordinates: true, Quality: true, StandingWave: true,
	}
	for _, whole := range []struct {
		name   string
		grid   Grid
		scale  float64
		rotate float64
	}{
		{"smithchart-options.png", Grid{Admittance: true, AdmittanceDensity: DensityCoarse}, 1, 0},
		{"smithchart-options-fine.png", Grid{Density: DensityFine, Admittance: true, AdmittanceDensity: DensityCoarse}, 1, 0},
		{"smithchart-options-zoom.png", Grid{Admittance: true, AdmittanceDensity: DensityCoarse}, 1.7, 0},
		{"smithchart-options-turned.png", Grid{Density: DensityCoarse}, 1, 180},
	} {
		var view View
		var pal Palette
		tt := uitest.Open(t, func() {
			pal = DefaultPalette(ui.Untrack(ui.Current().Theme))
			Chart(Props{
				View:    &view,
				Palette: &pal,
				Label:   "Feeder",
				Grid:    whole.grid,
				Labels:  labels,
				Scale:   whole.scale,
				Rotate:  whole.rotate,
				Points: []Point{
					{Z: Z{R: 1.92, X: -0.34}, Name: "Input"},
					{Z: Z{R: 0.35, X: 0.9}, Name: "Load", VSWR: true},
				},
				OnPick: func(Z) {},
			})
		}, 560, 480)
		tt.SetDark(true)
		tt.Frame()
		view.Show(Z{R: 0.35, X: 0.9})
		tt.Frame()
		saveShot(t, dir, whole.name, tt.Image())
	}
	// 最简图仅 sweep，证关网格非关整块 Chart。
	var pal Palette
	tt := uitest.Open(t, func() {
		pal = DefaultPalette(ui.Untrack(ui.Current().Theme))
		Chart(Props{
			Palette: &pal,
			Label:   "Feeder",
			Grid:    Grid{Density: DensityOff},
			Labels:  Labels{Axis: true},
			Traces: []Trace{{Name: "Sweep", Points: []Z{
				{R: 0.4, X: 1.2}, {R: 0.9, X: 0.4}, {R: 1.8, X: -0.2}, {R: 3.5, X: -1.1},
			}}},
		})
	}, 560, 480)
	tt.SetDark(true)
	tt.Frame()
	saveShot(t, dir, "smithchart-plain.png", tt.Image())
	quiet(t, tt)

}

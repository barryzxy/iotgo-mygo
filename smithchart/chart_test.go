package smithchart

import (
	"math"
	"os"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// flatPalette 为测试用纯色 Palette，按颜色判绘制来源。
// 线足够粗使单像素为纯色；字号与应用一致便于辨字。
func flatPalette() Palette {
	return Palette{
		Disk:    s.Hex("#002000"),
		Edge:    s.Hex("#ffffff"),
		Ring:    s.Hex("#00ff00"),
		Axis:    s.Hex("#ff00ff"),
		Fine:    s.Hex("#006060"),
		Tick:    s.Hex("#00ffff"),
		Text:    s.Hex("#ffff00"),
		Small:   s.Hex("#8000ff"),
		Trace:   s.Hex("#ff0000"),
		Mark:    s.Hex("#ff8000"),
		Readout: s.Hex("#00ff80"),
		VSWR:    s.Hex("#0000ff"),
		// 第二网、Q 弧、驻波各一色，便于判像素归属。
		// 色不与上层半透明混合，避免误判第三要素。
		Admittance: s.Hex("#0080ff"),
		Quality:    s.Hex("#ff0080"),
		Wave:       s.Hex("#ff60a0"),

		RingWidth:  2,
		EdgeWidth:  4,
		TraceWidth: 3,
		MarkWidth:  3,
		TickWidth:  2,
		FineWidth:  2,
		TextSize:   14,
		SmallSize:  12,
		Dot:        8,
	}
}

// chartTester 在盒内展示 Chart，默认可从 palette 取色，并返回 OnPick 结果。
//
// 收 t 是为了走 uitest.Open：四十几个用例共用这一扇窗，收尾那四项只要窗里有一处
// 读错了轮次，就红在这里一次而不是红得看不出根由。
func chartTester(t *testing.T, w, h int, props Props) (*ui.Tester, Palette, func() []Z) {
	pal := flatPalette()
	if props.Palette != nil {
		pal = *props.Palette
	} else {
		props.Palette = &pal
	}
	var got []Z
	props.OnPick = func(z Z) { got = append(got, z) }
	tt := uitest.Open(t, func() { Chart(props) }, float32(w), float32(h))
	tt.Frame()
	return tt, pal, func() []Z { return got }
}

// TestChartPaintsWhereItsMappingPutsIt 按映射落笔；盒内为圆非方；点在反射系数处非镜面对称误位。
func TestChartPaintsWhereItsMappingPutsIt(t *testing.T) {
	tt, pal, _ := chartTester(t, 320, 320, Props{
		Points: []Point{{Z: Z{R: 2, X: 1}}},
	})
	img := tt.Image()

	// 2+j1 对应 Γ=0.4+j0.2，r=160 圆心在盒中即 224,128；y 轴向上如同印刷图。
	if p := img.RGBAAt(224, 128); !isColor(p, pal.Mark) {
		t.Errorf("nothing of the point was painted at 224,128, only %v", p)
	}
	// 感抗应在轴上方而非下方。
	if p := img.RGBAAt(224, 192); isColor(p, pal.Mark) {
		t.Error("the point was mirrored under the axis it is above")
	}
	// 盘面为圆，角区不填面色。
	if n := painted(img, 0, 0, 320, 320, pal.Disk); n < 60000 || n > 81000 {
		t.Errorf("the disk's face covers %d of the box's 102400 pixels", n)
	}
	for _, c := range [][2]int{{2, 2}, {317, 2}, {2, 317}, {317, 317}} {
		if p := img.RGBAAt(c[0], c[1]); isColor(p, pal.Disk) {
			t.Errorf("the box's corner at %v is the disk's own face", c)
		}
	}
	// 缘圈须绘出，否则缘上无量可读。
	if n := painted(img, 0, 0, 320, 320, pal.Edge); n < 500 {
		t.Errorf("the disk's edge gave %d pixels, want its own stroke", n)
	}
}

// TestRimScaleIsPaintedOutsideTheEdge rim 刻度在边外空白，不可画在网面上当环。
func TestRimScaleIsPaintedOutsideTheEdge(t *testing.T) {
	tt, pal, _ := chartTester(t, 320, 320, Props{Labels: Labels{Rings: true}})
	img := tt.Image()
	// 盒留边空放下刻度与数字；短路刻度自左缘外伸。
	// 抽检盒左上象限，刻度与数字皆在边区非盘面中部。
	if n := painted(img, 0, 140, 80, 40, pal.Tick); n == 0 {
		t.Error("the rim's scale left no mark outside the disk's edge")
	}
	if n := paintedBlend(img, 0, 140, 80, 40, pal.Small, s.RGBA(255, 255, 255, 1)); n == 0 {
		t.Error("the scale's number at the short circuit was not painted")
	}
	if n := painted(img, 100, 150, 120, 20, pal.Tick); n > 0 {
		t.Errorf("%d pixels of the scale's marks were painted on the chart itself", n)
	}
	if n := paintedBlend(img, 100, 150, 120, 20, pal.Small, pal.Disk); n > 0 {
		t.Errorf("%d pixels of the scale's numbers were painted on the chart itself", n)
	}
}

// TestEveryRimColumnIsWritten 三列 rim 数字须全写且盒够宽；不可裁切或盖住网面。
func TestEveryRimColumnIsWritten(t *testing.T) {
	one, pal, _ := chartTester(t, 640, 640, Props{Labels: Labels{Rings: true}})
	plain := painted(one.Image(), 0, 0, 640, 640, pal.Small)
	tt, _, _ := chartTester(t, 640, 640, Props{Labels: AllLabels()})
	img := tt.Image()
	// 两列波长各五十处标数、角度三十六处，全 rim 远超单列字数。
	if n := painted(img, 0, 0, 640, 640, pal.Small); n <= plain+plain/2 {
		t.Errorf("the graduated rim painted %d pixels of figures, one column painted %d", n, plain)
	}
	// 数字不得落在读网格的盘面上。
	if n := painted(img, 300, 300, 100, 40, pal.Small); n > 0 {
		t.Errorf("%d pixels of the rim's numbers were painted over the disk", n)
	}
	for _, edge := range [4][4]int{{0, 0, 640, 1}, {0, 639, 640, 1}, {0, 0, 1, 640}, {639, 0, 1, 640}} {
		if n := painted(img, edge[0], edge[1], edge[2], edge[3], pal.Small); n > 0 {
			t.Errorf("%d pixels of the rim's numbers were painted at the box's own edge", n)
		}
	}
}

// TestATurnedChartPaintsItsReadingsThroughTheCentre 半转为导纳图：点经中心对称绘制与读回。
func TestATurnedChartPaintsItsReadingsThroughTheCentre(t *testing.T) {
	up := diskFor(ui.Rect{W: 400, H: 400}, 0)
	down := up.turned(math.Pi)
	if down.rot == up.rot {
		t.Fatal("turned left the disk where it was")
	}
	for _, g := range []Gamma{{Re: 1}, {Re: -1}, {Im: 1}, {Re: 0.4, Im: 0.2}} {
		x0, y0 := up.at(g)
		x1, y1 := down.at(g)
		if !nearly(float64(x0+x1), 2*float64(up.CX)) || !nearly(float64(y0+y1), 2*float64(up.CY)) {
			t.Errorf("%+v is painted at %v,%v rather than through the centre from %v,%v", g, x1, y1, x0, y0)
		}
		if back := down.gammaAt(x1, y1); !nearly(back.Re, g.Re) || !nearly(back.Im, g.Im) {
			t.Errorf("half a turn reads %+v back from its own painting as %+v", g, back)
		}
	}
	// rim 刻度随盘旋转，读盘而非读窗坐标。
	for _, angle := range []float64{0, math.Pi / 3, math.Pi, -math.Pi / 2} {
		x0, y0 := down.out(angle, down.R)
		x1, y1 := down.at(Gamma{Re: math.Cos(angle), Im: math.Sin(angle)})
		if !nearly(float64(x0), float64(x1)) || !nearly(float64(y0), float64(y1)) {
			t.Errorf("the rim's mark at %+v stands %v,%v, its own edge %v,%v", angle, x0, y0, x1, y1)
		}
	}
}

// TestPointerPicksThePlaceATurnedChartPaints 四分之一转为同映射旋转，指针仍读原盘测量。
func TestPointerPicksThePlaceATurnedChartPaints(t *testing.T) {
	up := diskFor(ui.Rect{W: 400, H: 400}, 0)
	right := up.turned(math.Pi / 2)
	for _, g := range []Gamma{{Re: 1}, {Im: 1}, {Re: 0.4, Im: 0.2}} {
		// 图顺时针转四分之一等价于点逆时针转四分之一，覆盖只旋一半的映射。
		x0, y0 := up.at(Gamma{Re: g.Im, Im: -g.Re})
		x1, y1 := right.at(g)
		if !nearly(float64(x0), float64(x1)) || !nearly(float64(y0), float64(y1)) {
			t.Errorf("%+v on a quarter-turned chart is at %v,%v, not %v,%v", g, x1, y1, x0, y0)
		}
	}

	var view View
	tt, _, got := chartTester(t, 320, 320, Props{View: &view, Rotate: 90, Label: "Feeder"})
	// 直图 2+j1 在 224,128，转 90° 后到 192,224。
	view.Show(Z{R: 2, X: 1})
	tt.Frame()
	tt.MoveTo(ui.Point{X: 192, Y: 224})
	tt.Frame()
	if !view.Shown || math.Abs(view.Picked.R-2) > 0.01 || math.Abs(view.Picked.X-1) > 0.01 {
		t.Errorf("the place a turned chart painted 2 + j1 at reads %v", view.Picked)
	}
	tt.ClickAt(ui.Point{X: 192, Y: 224})
	tt.Frame()
	if p := got(); len(p) != 1 || math.Abs(p[0].R-2) > 0.01 {
		t.Errorf("letting go on a turned chart told the app %v", got())
	}
}

// TestPointerPicksTheImpedanceItIsOver 指针处阻抗与网格同映射；仅点击上报 app。
func TestPointerPicksTheImpedanceItIsOver(t *testing.T) {
	var view View
	tt, _, got := chartTester(t, 320, 320, Props{View: &view, Label: "Feeder"})

	tt.MoveTo(ui.Point{X: 224, Y: 128})
	tt.Frame()
	if !view.Shown {
		t.Fatal("the pointer on the chart's face reads nothing")
	}
	if math.Abs(view.Picked.R-2) > 0.01 || math.Abs(view.Picked.X-1) > 0.01 {
		t.Errorf("224,128 read as %v, want the 2 + j1 painted there", view.Picked)
	}
	if n := len(got()); n != 0 {
		t.Errorf("moving the pointer told the app %v, want a reading only", got())
	}

	tt.ClickAt(ui.Point{X: 224, Y: 128})
	tt.Frame()
	if p := got(); len(p) != 1 || math.Abs(p[0].R-2) > 0.01 || math.Abs(p[0].X-1) > 0.01 {
		t.Errorf("letting go there told the app %v", got())
	}
}

// TestPointerOffTheDiskReadsNothing 盘外无源阻抗可读，移出应清空且不点击上报。
func TestPointerOffTheDiskReadsNothing(t *testing.T) {
	var view View
	tt, _, got := chartTester(t, 320, 320, Props{View: &view, Label: "Feeder"})

	tt.MoveTo(ui.Point{X: 224, Y: 128})
	tt.Frame()
	if !view.Shown {
		t.Fatal("a place on the chart's face reads nothing")
	}
	// 盒角距中心约 1.37 倍半径，已在盘外。
	tt.MoveTo(ui.Point{X: 5, Y: 5})
	tt.Frame()
	if view.Shown {
		t.Errorf("the box's corner reads %v, where nothing passive is", view.Picked)
	}
	tt.ClickAt(ui.Point{X: 5, Y: 5})
	tt.Frame()
	if n := len(got()); n != 0 {
		t.Errorf("letting go off the chart told the app %v", got())
	}
}

// TestArrowsWalkTheReadingAroundTheChart 方向键移动读数、Enter 确认；开路须保留 Place。
func TestArrowsWalkTheReadingAroundTheChart(t *testing.T) {
	var view View
	tt, _, got := chartTester(t, 320, 320, Props{View: &view, Label: "Feeder"})

	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Feeder") {
		t.Fatal("Tab does not focus the chart")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	// 自匹配中心右移一步 |Γ|≈0.02，约 R=1.04、X=0。
	if math.Abs(view.Picked.R-1.0408163265306123) > 1e-9 || math.Abs(view.Picked.X) > 1e-9 {
		t.Errorf("one step right reads %v", view.Picked)
	}
	if n := len(got()); n != 0 {
		t.Errorf("an arrow told the app %v, want a reading until Enter", got())
	}

	for range 100 {
		tt.Key(0, ui.KeyRight)
	}
	tt.Frame()
	if !view.Shown {
		t.Fatal("walking out to the edge of the chart lost the reading")
	}
	if m := view.gamma.Magnitude(); m > 1 {
		t.Errorf("the reading walked %v of the radius out, off the disk", m)
	}
	if s := FormatZ(view.Picked); s != infinity {
		t.Errorf("the open circuit reads %q, want it said as an open", s)
	}
	// 开路应用 Place 而非 Z 往返，因开路 Z 无法映回图上。
	if g := view.Place(); g != (Gamma{Re: 1}) {
		t.Errorf("Place reads %+v at the open circuit, want the edge it stands on", g)
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if p := got(); len(p) != 1 || !math.IsInf(p[0].R, 1) {
		t.Errorf("Enter told the app %v", got())
	}
	// 读数为绘制非文本，读屏仅听 Chart 无障碍描述。
	tt.UseScreenReader()
	tt.Frame()
	info, ok := tt.AccessNamed("Feeder")
	if !ok {
		t.Fatal("the chart is not in the accessibility tree")
	}
	if want := FormatZ(view.Picked); info.Description != want {
		t.Errorf("the chart says %q about itself, want %q", info.Description, want)
	}
}

// TestStillChartAsksNoFrames 静态 Chart 不请求后续帧。
func TestStillChartAsksNoFrames(t *testing.T) {
	tt, _, _ := chartTester(t, 320, 320, Props{
		Points: []Point{{Z: Z{R: 1.92, X: -0.34}, Name: "Input", VSWR: true}},
		Labels: Labels{Rings: true, Resistance: true, Reactance: true},
	})
	if n := framesAt(tt); n != 0 {
		t.Errorf("a chart at rest asked for %d frames", n)
	}
}

// framesAt 统计静帧一秒内请求的 Frame 次数。
func framesAt(tt *ui.Tester) int {
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	asked := 0
	for range 60 {
		tt.Advance(time.Second / 60)
		if tt.FrameRequested() {
			asked++
			tt.Frame()
		}
	}
	return asked
}

// TestChartPicture 整图人工目检；MM_FRAMES 为输出目录，不断言像素；深浅主题各存一张。
func TestChartPicture(t *testing.T) {
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip("set MM_FRAMES to write a smithchart picture")
	}
	// 馈线 sweep 带与两侧测量点。
	var sweep []Z
	for i := range 41 {
		m := 0.3 + float64(i)*0.012
		sweep = append(sweep, At(math.Pi*(0.6-float64(i)*0.022), m).Z())
	}
	for _, dark := range []bool{false, true} {
		name := "smithchart.png"
		if dark {
			name = "smithchart-dark.png"
		}
		var view View
		var pal Palette
		tt := uitest.Open(t, func() {
			pal = DefaultPalette(ui.Untrack(ui.Current().Theme))
			Chart(Props{
				View:    &view,
				Palette: &pal,
				Label:   "Feeder",
				Labels:  Labels{Rings: true, Resistance: true, Reactance: true},
				Points: []Point{
					{Z: Z{R: 1.92, X: -0.34}, Name: "Input"},
					{Z: Z{R: 0.35, X: 0.9}, Name: "Load", VSWR: true},
				},
				Traces: []Trace{{Name: "Sweep", Points: sweep}},
				OnPick: func(Z) {},
			})
		}, 560, 480)
		tt.SetDark(dark)
		tt.Frame()
		// 此盒圆半径 220，指针处约 0.5+j0.4 及伴随读数。
		tt.MoveTo(ui.Point{X: 390, Y: 152})
		tt.Frame()
		saveShot(t, dir, name, tt.Image())
	}
	// 另存全标注导纳向图供对照印刷图；不断言像素。
	var pal Palette
	tt := uitest.Open(t, func() {
		pal = DefaultPalette(ui.Untrack(ui.Current().Theme))
		Chart(Props{
			Palette: &pal,
			Label:   "Feeder",
			Labels:  AllLabels(),
			Rotate:  180,
			Points: []Point{
				{Z: Z{R: 1.92, X: -0.34}, Name: "Input", VSWR: true},
			},
			Traces: []Trace{{Name: "Sweep", Points: sweep}},
		})
	}, 560, 480)
	tt.Frame()
	saveShot(t, dir, "smithchart-full.png", tt.Image())
	quiet(t, tt)

}

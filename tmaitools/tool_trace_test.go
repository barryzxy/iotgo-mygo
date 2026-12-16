package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 那条曲线的两个系数是它全部的区别所在：外层 0.048、内层 0.024，认不得的层号退外层
// （外层是常见的那一种，也是不吃亏的那一种——同一块铜按内层算会说它只能带一半）。
func TestIpcLayer(t *testing.T) {
	for _, tc := range []struct {
		in   int
		want float64
	}{{0, 0.048}, {1, 0.024}, {7, 0.048}, {-2, 0.048}} {
		if got := ipcK(tc.in); got != tc.want {
			t.Errorf("ipcK(%d) = %v, want %v", tc.in, got, tc.want)
		}
	}
	// 内层要的面积接近外层两倍：那一倍之差是这件工具最想让人看见的数。
	out, in := ipcArea(1, 10, 0), ipcArea(1, 10, 1)
	if in/out < 2.4 {
		t.Errorf("internal area %v against external %v, want the embedded copper to need far more", in, out)
	}
	for _, tc := range []struct {
		amps, rise float64
		layer      int
	}{
		{0, 10, 0}, {1, 0, 0}, {-1, 10, 0}, {1, -5, 1},
	} {
		if got := ipcArea(tc.amps, tc.rise, tc.layer); got != 0 {
			t.Errorf("ipcArea(%v, %v) = %v, want nothing out of numbers that are not above zero", tc.amps, tc.rise, got)
		}
	}
}

// 反解与正算必须咬合：那条曲线在书上写成 I = k·ΔT^0.44·A^0.725，这一件做的是它的逆运算，
// 指数或系数抄错一位，来回一趟就对不上。
func TestIpcRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		amps, rise float64
		layer      int
	}{
		{1, 10, 0}, {1, 10, 1}, {2.5, 20, 0}, {0.3, 100, 1},
	} {
		area := ipcArea(tc.amps, tc.rise, tc.layer)
		if got := ipcAmps(area, tc.rise, tc.layer); math.Abs(got-tc.amps) > 1e-9*tc.amps {
			t.Errorf("ipcAmps(ipcArea(%v, %v, %d)) = %v, want the current back", tc.amps, tc.rise, tc.layer, got)
		}
	}
	// 温升放到四倍，面积省掉一大半但省不到一半：曲线里那个 0.44 次方说的就是这件事。
	// 把指数抄成 1 会让这个比值正好是 0.25。
	if r := ipcArea(1, 40, 0) / ipcArea(1, 10, 0); r < 0.4 || r > 0.47 {
		t.Errorf("a forty degree rise needs %v of the ten degree area, want a bit under half", r)
	}
}

// 铜厚那四挡要就是 datasheet 上那一层：1 oz 是 1.37 mil（35 µm），0.5 oz 是它的一半。
// 认不得的挡位退 1 oz——板上九成走线按那一层算。
func TestTraceTables(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{0, 0}, {3, 3}, {-1, 1}, {9, 1},
	} {
		if got := clampTo(tc.in, len(trOzMil), 1); got != tc.want {
			t.Errorf("clampTo(%d, 4, 1) = %d, want %d", tc.in, got, tc.want)
		}
	}
	for _, tc := range []struct{ oz, want int }{{0, 0}, {1, 1}, {2, 2}, {3, 3}} {
		if got := trOzOf(tc.oz); math.Abs(got-trOzMil[tc.want]) > 1e-12 {
			t.Errorf("trOzOf(%d) = %v, want %v", tc.oz, got, trOzMil[tc.want])
		}
	}
	if got := trOzOf(1); math.Abs(got-1.37) > 1e-9 {
		t.Errorf("one ounce = %v mil, want the 35 micron layer", got)
	}
	for _, tc := range []struct{ in, want int }{{10, 10}, {100, 100}, {15, 10}, {0, 10}, {-9, 10}} {
		if got := trRiseOf(tc.in); got != tc.want {
			t.Errorf("trRiseOf(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	for _, tc := range []struct{ in, want int }{{0, 0}, {1, 1}, {2, 0}, {-3, 0}} {
		if got := trLayerOf(tc.in); got != tc.want {
			t.Errorf("trLayerOf(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	// 线宽是面积除以铜厚：同样 16 平方密耳，2 oz 上只要一半宽。厚铜那挡容易算反，
	// 反过来除会得到「厚铜要更宽的线」。
	if got := trWidthMil(16.2966, 1.37); math.Abs(got-11.8953) > 1e-3 {
		t.Errorf("trWidthMil = %v, want the ounce table's 11.9 mil", got)
	}
	if got := trWidthMil(16.2966, 2.74); math.Abs(got-trWidthMil(16.2966, 1.37)/2) > 1e-9 {
		t.Errorf("doubling the copper gave %v, want half the width", got)
	}
	for _, tc := range []struct{ area, oz float64 }{{0, 1.37}, {16, 0}} {
		if got := trWidthMil(tc.area, tc.oz); got != 0 {
			t.Errorf("trWidthMil(%v, %v) = %v, want zero instead of infinity", tc.area, tc.oz, got)
		}
	}
}

// 那一格读不出正数就那一句：三排钮都是档位，不产生第二种错。
func TestTraceComplain(t *testing.T) {
	o := TraceWidthToolOptions{Bad: "B"}
	for _, tc := range []struct{ amps, want string }{
		{"1", ""}, {"", ""}, {" 2.5 ", ""}, {"ab", "B"}, {"0", "B"}, {"-1", "B"}, {"1,5", ""},
	} {
		if got := traceComplain(tc.amps, o); got != tc.want {
			t.Errorf("traceComplain(%q) = %q, want %q", tc.amps, got, tc.want)
		}
	}
}

// 面板那一路要钉的是：三排钮里任何一排都要动三行读数，而那一格电流一个字都不许被改写。
func TestTraceTool(t *testing.T) {
	amps := 1.0
	rise, copper, layer := 10, 1, 0
	tt := ui.NewTester(func() {
		TraceWidthTool("trace", &amps, &rise, &copper, &layer, TraceWidthToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	// 一安、十度、外层 1 oz：那条曲线上最常被抄的一行是「大约 0.3 毫米」。
	click(t, tt, "Trace area Copy")
	if got := tt.Clipboard(); got != "16.3 mil²" {
		t.Errorf("area = %q, want the curve's sixteen square mils", got)
	}
	click(t, tt, "Width (mm) Copy")
	if got := tt.Clipboard(); got != "0.3 mm" {
		t.Errorf("width = %q, want the third of a millimetre", got)
	}
	// 换内层：面积与线宽一起翻上去，宿主那个层号也跟着写回。
	click(t, tt, "Internal")
	if layer != 1 {
		t.Errorf("host layer = %d, want it written back", layer)
	}
	click(t, tt, "Width (mil) Copy")
	if got := tt.Clipboard(); got != "30.94 mil" {
		t.Errorf("internal width = %q, want the buried copper to need twice as wide", got)
	}
	// 换 2 oz：铜厚一倍，线宽减半，面积那行不动——它只跟电流与温升有关。
	click(t, tt, "2")
	if copper != 2 {
		t.Errorf("host copper = %d, want the 2 oz index", copper)
	}
	click(t, tt, "Trace area Copy")
	if got := tt.Clipboard(); got != "42.39 mil²" {
		t.Errorf("area = %q after switching weight, want it left alone", got)
	}
	click(t, tt, "Width (mil) Copy")
	if got := tt.Clipboard(); got != "15.47 mil" {
		t.Errorf("width = %q, want half of the one ounce figure", got)
	}
	// 温升放到 50 度：三行一起收细，这是「允许它热一点」那一挡。
	click(t, tt, "50")
	if rise != 50 {
		t.Errorf("host rise = %d, want it written back", rise)
	}
	click(t, tt, "Trace area Copy")
	if got := tt.Clipboard(); got != "15.96 mil²" {
		t.Errorf("area = %q, want it down with the allowed rise", got)
	}
	// 敲进一格读不出的串：报那一句，且不许动宿主。
	click(t, tt, "Current (A)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("2a")
	tt.Frame()
	find(t, tt, "not a number above zero")
	if amps != 1 {
		t.Errorf("host current = %v after a bad draft, want it left alone", amps)
	}
	// 认不得的温升在装配那一轮就退了：钮要有一颗亮着，不能出现「没亮但按 15 度算」。
	odd := 15
	tt2 := ui.NewTester(func() {
		TraceWidthTool("trace", &amps, &odd, &copper, &layer, TraceWidthToolOptions{})
	}, 560, 640)
	tt2.Advance(300 * time.Millisecond)
	if odd != 10 {
		t.Errorf("host rise = %d, want it snapped to the conservative row", odd)
	}
	panics(t, "TraceWidthTool without a label", func() {
		render(func() { TraceWidthTool("", &amps, &rise, &copper, &layer, TraceWidthToolOptions{}) })
	})
	panics(t, "TraceWidthTool without a bound pointer", func() {
		render(func() { TraceWidthTool("trace", &amps, &rise, nil, &layer, TraceWidthToolOptions{}) })
	})
}

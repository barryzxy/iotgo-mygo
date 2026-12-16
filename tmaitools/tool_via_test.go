package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 温升那四挡是表上写死的，认不得的度数一律退到最保守的 10：过孔埋在介质里，
// 宁可说它带不了几安，不能说它能带 50 度那一档。
func TestViaRise(t *testing.T) {
	for _, tc := range []struct{ in, want int }{{10, 10}, {20, 20}, {30, 30}, {50, 50}, {15, 10}, {0, 10}, {100, 10}, {-9, 10}} {
		if got := vgRiseOf(tc.in); got != tc.want {
			t.Errorf("vgRiseOf(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

// 摊平那一步是这件工具的全部道理：宽是 π·d，面积是 π·d·t。0.3 孔 25 µm 镀铜
// 展开就是 0.94 毫米宽、36.5 平方密耳——与公开计算器上那一行对得上。
func TestViaMath(t *testing.T) {
	if got := viaWidthMM(0.3); math.Abs(got-0.94248) > 1e-5 {
		t.Errorf("viaWidthMM(0.3) = %v, want the circumference", got)
	}
	if got := viaAreaMil(0.3, 25); math.Abs(got-36.52) > 0.01 {
		t.Errorf("viaAreaMil(0.3, 25) = %v, want the 36.5 square mils", got)
	}
	// 读不出正数就一个数都不给：留 0 比留 NaN 好，留 NaN 会让下一行跟着变 NaN。
	for _, tc := range []struct{ hole, plating float64 }{{0, 25}, {-1, 25}, {0.3, 0}, {0.3, -5}} {
		if got := viaAreaMil(tc.hole, tc.plating); got != 0 {
			t.Errorf("viaAreaMil(%v, %v) = %v, want zero", tc.hole, tc.plating, got)
		}
		if got := viaWidthMM(tc.hole); got != 0 && tc.hole <= 0 {
			t.Errorf("viaWidthMM(%v) = %v, want zero", tc.hole, got)
		}
	}
	// 两个方向的单调：镀层加厚、允许温升放宽，载流都只许涨。反了就是指数抄错。
	base := viaAmps(0.3, 25, 10)
	if got := viaAmps(0.3, 35, 10); got <= base {
		t.Errorf("thicker plating gave %v against %v, want more current", got, base)
	}
	if got := viaAmps(0.3, 25, 50); got <= base {
		t.Errorf("a looser rise gave %v against %v, want more current", got, base)
	}
	// 孔大十倍，载流只涨几倍（0.725 次方），不是十倍——这条能把「面积忘了换算」抓出来。
	if got, want := viaAmps(3, 25, 10), 10*base; got >= want {
		t.Errorf("a ten times bigger hole gave %v, want it under %v", got, want)
	}
}

// 两格读不出正数就那一句：温升那一排是档位，不产生第二种错。
func TestViaComplain(t *testing.T) {
	o := ViaCurrentToolOptions{Bad: "B"}
	for _, tc := range []struct{ hole, plating, want string }{
		{"0.3", "25", ""},
		{"", "25", ""},
		{"0.3", "", ""},
		{"ab", "25", "B"},
		{"0.3", "x", "B"},
		{"0", "25", "B"},
		{"0.3", "-1", "B"},
		{"0,3", "25", ""},
	} {
		if got := viaComplain(tc.hole, tc.plating, o); got != tc.want {
			t.Errorf("viaComplain(%q, %q) = %q, want %q", tc.hole, tc.plating, got, tc.want)
		}
	}
}

// 面板那一路要钉的是：换温升只动载流那一行，改镀铜厚要动两行，而三行读数都不回写宿主。
func TestViaTool(t *testing.T) {
	hole, plating, rise := 0.3, 25.0, 10
	tt := ui.NewTester(func() {
		ViaCurrentTool("via", &hole, &plating, &rise, ViaCurrentToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Unrolled width Copy")
	if got := tt.Clipboard(); got != "0.94 mm" {
		t.Errorf("width = %q, want the circumference of a 0.3 hole", got)
	}
	click(t, tt, "Barrel area Copy")
	if got := tt.Clipboard(); got != "36.52 mil²" {
		t.Errorf("area = %q, want the 36.5 square mils", got)
	}
	click(t, tt, "Current capacity Copy")
	if got := tt.Clipboard(); got != "1.8 A" {
		t.Errorf("current = %q, want a bit under two amps", got)
	}
	// 温升放宽到 30 度：只有载流那一行跟着动，宽与面积跟度数无关。
	click(t, tt, "30")
	if rise != 30 {
		t.Errorf("host rise = %d, want it written back", rise)
	}
	click(t, tt, "Current capacity Copy")
	if got := tt.Clipboard(); got != "2.91 A" {
		t.Errorf("current = %q, want it up with the allowed rise", got)
	}
	click(t, tt, "Barrel area Copy")
	if got := tt.Clipboard(); got != "36.52 mil²" {
		t.Errorf("area = %q after switching rise, want it left alone", got)
	}
	// 镀铜加厚到 35 µm：面积与载流一起上去。
	click(t, tt, "Plating (µm)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("35")
	tt.Frame()
	click(t, tt, "Barrel area Copy")
	if got := tt.Clipboard(); got != "51.13 mil²" {
		t.Errorf("area = %q, want the thicker barrel", got)
	}
	// 敲进一格读不出的串：报那一句，且不许动宿主。
	click(t, tt, "Hole (mm)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("0.3x")
	tt.Frame()
	find(t, tt, "not a number above zero")
	if hole != 0.3 {
		t.Errorf("host hole = %v after a bad draft, want it left alone", hole)
	}
	// 认不得的温升在装配那一轮就退了：钮要有一颗亮着，不能出现「没亮但按 15 度算」。
	odd := 15
	tt2 := ui.NewTester(func() {
		ViaCurrentTool("via", &hole, &plating, &odd, ViaCurrentToolOptions{})
	}, 560, 640)
	tt2.Advance(300 * time.Millisecond)
	if odd != 10 {
		t.Errorf("host rise = %d, want it snapped to the conservative row", odd)
	}
	// 宿主自己加厚镀层：草稿要跟着改口径，否则框里留着旧数、读数是新的。
	plating = 70
	tt2.Advance(100 * time.Millisecond)
	click(t, tt2, "Barrel area Copy")
	if got := tt2.Clipboard(); got != "102.26 mil²" {
		t.Errorf("area = %q, want the host's new plating", got)
	}
	if plating != 70 {
		t.Errorf("host plating = %v after reading, want the readings not to write back", plating)
	}
	// 缺参就 panic：三格少绑一根指针，那一行就读不出完整的数（与各件同一条口径）。
	panics(t, "ViaCurrentTool without a label", func() {
		render(func() { ViaCurrentTool("", &hole, &plating, &rise, ViaCurrentToolOptions{}) })
	})
	panics(t, "ViaCurrentTool without a bound pointer", func() {
		render(func() { ViaCurrentTool("via", &hole, nil, &rise, ViaCurrentToolOptions{}) })
	})
}

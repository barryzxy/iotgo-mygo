package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 电容那两格摊成法特时要跨六个数量级：档位错一格，时间常数就差一千倍，抄进采样延时的数
// 也跟着错一千倍。所以档位只认那三档，越界退回 nF 而不是硬算。
func TestRCMath(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{-12, -12}, {-9, -9}, {-6, -6}, {0, -9}, {-7, -9}, {-15, -9}, {3, -9},
	} {
		if got := rcUnitClamp(tc.in); got != tc.want {
			t.Errorf("rcUnitClamp(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	for _, tc := range []struct {
		v    float64
		unit int
		want float64
	}{
		{100, -9, 1e-7},
		{100, -12, 1e-10},
		{22, -6, 2.2e-5},
		{470, -12, 4.7e-10},
		{100, -8, 1e-7},
	} {
		if got := rcFarad(tc.v, tc.unit); math.Abs(got-tc.want) > tc.want*1e-9 {
			t.Errorf("rcFarad(%v, %d) = %v, want %v", tc.v, tc.unit, got, tc.want)
		}
	}
	// 0 Ω 与 0 F 各意味着「没有电阻」与「没有电容」，那都不是一级滤波，而 1/2πRC 会在那时候
	// 炸出一个 +Inf 摆到面板上。
	for _, tc := range []struct {
		ohms, farads, want float64
	}{
		{1000, 1e-7, 1e-4},
		{1e4, 1e-10, 1e-6},
		{0, 1e-7, 0},
		{1000, 0, 0},
		{-1000, 1e-7, 0},
	} {
		if got := rcTau(tc.ohms, tc.farads); math.Abs(got-tc.want) > 1e-15 {
			t.Errorf("rcTau(%v, %v) = %v, want %v", tc.ohms, tc.farads, got, tc.want)
		}
	}
	if got := rcCut(0, 0); got != 0 {
		t.Errorf("rcCut(0, 0) = %v, want 0 rather than +Inf", got)
	}
	// 拐角是 τ 的倒数除以 2π，两者不能各算各的：一处取整就会让「1 µs」与「159 kHz」对不上。
	if got := rcCut(1000, 1e-7); math.Abs(got-1/(2*math.Pi*1e-4)) > 1e-6 {
		t.Errorf("rcCut(1000, 1e-7) = %v, want 1591.55 Hz", got)
	}
	// 「1 % 以内」是 ln(100) 个 τ，而不是课本上随手写的 5τ（那是 0.67 %）。
	if got := rcSettle(1000, 1e-7); math.Abs(got-1e-4*math.Log(100)) > 1e-12 {
		t.Errorf("rcSettle(1000, 1e-7) = %v, want 460.52 µs", got)
	}
	if got := rcSettle(0, 0); got != 0 {
		t.Errorf("rcSettle(0, 0) = %v, want 0 with the time constant", got)
	}
}

// 单位前缀挑错一档，读数就换了一个数量级：100 ns 的时间常数印成「0 µs」等于说没接电容，
// 1.59 GHz 的拐角印成「1591 MHz」等于让人以为是射高频段。负数那一档是给 4-20 mA 那件的。
func TestRCTiers(t *testing.T) {
	for _, tc := range []struct {
		v    float64
		unit string
		want string
	}{
		{1e-10, "s", "100 ps"},
		{1e-7, "s", "100 ns"},
		{1e-4, "s", "100 µs"},
		{0.0012, "s", "1.2 ms"},
		{2.5, "s", "2.5 s"},
		{1591.5494, "Hz", "1.59 kHz"},
		{159154.94, "Hz", "159.15 kHz"},
		{1.5915e6, "Hz", "1.59 MHz"},
		{1.5915e9, "Hz", "1.59 GHz"},
		{-1, "V", "-1 V"},
		{-0.00075, "A", "-750 µA"},
	} {
		if got := siText(tc.v, tc.unit); got != tc.want {
			t.Errorf("siText(%v, %q) = %q, want %q", tc.v, tc.unit, got, tc.want)
		}
	}
}

// 空草稿不是错：那只是还没打字。两格里任一格读不出正数才报那一句，报的是「改字」而不是
// 「换电容」——这一件没有第二句可指。
func TestRCComplain(t *testing.T) {
	o := RCToolOptions{Bad: "B"}
	for _, tc := range []struct {
		ohms, farads string
		want         string
	}{
		{"10k", "100", ""},
		{"1000", "470", ""},
		{"", "", ""},
		{"10k", "", ""},
		{"ab", "100", "B"},
		{"0", "100", "B"},
		{"10k", "ab", "B"},
		{"10k", "0", "B"},
	} {
		if got := rcComplain(tc.ohms, tc.farads, o); got != tc.want {
			t.Errorf("rcComplain(%q, %q) = %q, want %q", tc.ohms, tc.farads, got, tc.want)
		}
	}
}

// 面板那一路要钉的是：三行读数报的是同一次计算，换电容档位三行一起跟着换数量级，
// 电阻读不出时三行一起撤掉，以及宿主在别处改数时读数跟上。
func TestRCTool(t *testing.T) {
	ohms, cap, unit := 1000.0, 100.0, -9
	tt := ui.NewTester(func() {
		RCTool("rc", &ohms, &cap, &unit, RCToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Time constant Copy")
	if got := tt.Clipboard(); got != "100 µs" {
		t.Errorf("tau = %q, want 1 kΩ × 100 nF", got)
	}
	click(t, tt, "Cut-off Copy")
	if got := tt.Clipboard(); got != "1.59 kHz" {
		t.Errorf("cut-off = %q, want 1 over 2πRC", got)
	}
	click(t, tt, "Within 1 % Copy")
	if got := tt.Clipboard(); got != "460.52 µs" {
		t.Errorf("settle = %q, want ln(100) time constants", got)
	}
	// 换 pF：三行一起降三个数量级，档位那一档不跟着动就会把 100 ns 印成「0 µs」。
	click(t, tt, "pF")
	if unit != -12 {
		t.Errorf("host unit = %d, want it written back", unit)
	}
	click(t, tt, "Time constant Copy")
	if got := tt.Clipboard(); got != "100 ns" {
		t.Errorf("tau = %q after switching to pF, want 1 kΩ × 100 pF", got)
	}
	click(t, tt, "Cut-off Copy")
	if got := tt.Clipboard(); got != "1.59 MHz" {
		t.Errorf("cut-off = %q, want three decades up", got)
	}
	click(t, tt, "Within 1 % Copy")
	if got := tt.Clipboard(); got != "460.52 ns" {
		t.Errorf("settle = %q, want it moved with the other two", got)
	}
	// 换电阻那一格认「10k」：那是这一件最常填的写法，读成 10 会把 τ 差一千倍。
	click(t, tt, "Resistance (Ω)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("10k")
	tt.Frame()
	if ohms != 10000 {
		t.Errorf("host ohms = %v, want 10k read as a resistance", ohms)
	}
	click(t, tt, "Time constant Copy")
	if got := tt.Clipboard(); got != "1 µs" {
		t.Errorf("tau = %q, want 10 kΩ × 100 pF", got)
	}
	click(t, tt, "Cut-off Copy")
	if got := tt.Clipboard(); got != "159.15 kHz" {
		t.Errorf("cut-off = %q, want 1 over 2πRC", got)
	}
	// 读不出数的草稿：报那一句，且不许动宿主。
	click(t, tt, "Resistance (Ω)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("ab")
	tt.Frame()
	find(t, tt, "not a number above zero")
	if ohms != 10000 {
		t.Errorf("host ohms = %v after a bad draft, want it left alone", ohms)
	}
	// 宿主把电容撤成 0：三行一起撤掉，而不是留三行 0（那是「没接电容」的样子，
	// 与「这一格还没填」恰好相反，而后者才是当时的实情）。
	cap = 0
	tt.Advance(100 * time.Millisecond)
	missing(t, tt, "Time constant Copy")
	missing(t, tt, "Cut-off Copy")
	missing(t, tt, "Within 1 % Copy")
	// 读数不回写：这一件改值只有那一格电阻、那一格电容与档位。
	if ohms != 10000 || cap != 0 || unit != -12 {
		t.Errorf("host values = %v/%v/%d, want the readings not to write back", ohms, cap, unit)
	}
}

// 一位一位敲一个数（每敲一个过一帧，那才是真人的节奏）：电容那一格只认纯数，所以敲到一半的
// 「47」也要算——它算出来的是一级存在的滤波，而不是等到敲完才第一次出数。
func TestRCToolTyping(t *testing.T) {
	ohms, cap, unit := 1000.0, 100.0, -12
	tt := ui.NewTester(func() {
		RCTool("rctype", &ohms, &cap, &unit, RCToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Capacitance")
	tt.Key(ui.Cmd, ui.KeyA)
	for _, r := range "470" {
		tt.Type(string(r))
		tt.Frame()
	}
	if cap != 470 {
		t.Errorf("host capacitance = %v, want 470", cap)
	}
	// 1 kΩ × 470 pF = 4.7e-7 s：那一档落在 n 与 µ 的交界以下，前缀必须跟着降。
	click(t, tt, "Time constant Copy")
	if got := tt.Clipboard(); got != "470 ns" {
		t.Errorf("tau = %q, want 1 kΩ × 470 pF", got)
	}
	click(t, tt, "Cut-off Copy")
	if got := tt.Clipboard(); got != "338.63 kHz" {
		t.Errorf("cut-off = %q, want 1 over 2πRC", got)
	}
	// 档位升到 nF：同一个数摊成 4.7e-7，三行一起升三个数量级。
	click(t, tt, "nF")
	if unit != -9 {
		t.Errorf("host unit = %d, want -9", unit)
	}
	click(t, tt, "Time constant Copy")
	if got := tt.Clipboard(); got != "470 µs" {
		t.Errorf("tau = %q after switching to nF, want 1 kΩ × 470 nF", got)
	}
	click(t, tt, "Cut-off Copy")
	if got := tt.Clipboard(); got != "338.63 Hz" {
		t.Errorf("cut-off = %q, want three decades down", got)
	}
}

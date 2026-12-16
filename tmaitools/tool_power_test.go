package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 额定值是抄 datasheet 抄进来的，越界与认不得的档位都得有个落点：退到 0805（板上最常见的
// 那一颗）而不是退到第一档，因为拿 0402 的 1/16 W 去判一颗 0805 会把好设计说成坏的。
func TestPwrPackages(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{0, 0}, {4, 4}, {-1, 2}, {5, 2}, {99, 2},
	} {
		if got := pwrPkgClamp(tc.in); got != tc.want {
			t.Errorf("pwrPkgClamp(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	// 表里的数要就是 datasheet 上那一个：1/16 W 摊成 63 mW 会让占比那一行差出半成。
	for _, tc := range []struct {
		pkg  int
		want float64
	}{{0, 1.0 / 16}, {1, 0.1}, {2, 0.125}, {3, 0.25}, {4, 1}, {7, 0.125}} {
		if got := pwrRatedOf(tc.pkg); math.Abs(got-tc.want) > 1e-12 {
			t.Errorf("pwrRatedOf(%d) = %v, want %v", tc.pkg, got, tc.want)
		}
	}
}

// U²/R 这一路最容易错的是量级：100 Ω 与 10 kΩ 差两个数量级，而「最大电压」要跟着阻值走
// 而不是跟着封装那一句话走——同样 125 mW，10 kΩ 上是 35 V，100 Ω 上只有 3.5 V。
func TestPwrMath(t *testing.T) {
	for _, tc := range []struct {
		volt, ohms, want float64
	}{
		{5, 1000, 0.025},
		{12, 100, 1.44},
		{0, 1000, 0},
		{5, 0, 0},
		{-5, 1000, 0},
	} {
		if got := pwrWatts(tc.volt, tc.ohms); math.Abs(got-tc.want) > 1e-12 {
			t.Errorf("pwrWatts(%v, %v) = %v, want %v", tc.volt, tc.ohms, got, tc.want)
		}
	}
	for _, tc := range []struct {
		watts, rated, want float64
	}{
		{0.1, 0.125, 80},
		{0.25, 0.125, 200},
		{0, 0.125, 0},
		{0.1, 0, 0},
	} {
		if got := pwrShare(tc.watts, tc.rated); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("pwrShare(%v, %v) = %v, want %v", tc.watts, tc.rated, got, tc.want)
		}
	}
	for _, tc := range []struct {
		rated, ohms, want float64
	}{
		{0.125, 10000, 35.355339},
		{0.125, 100, 3.5355339},
		{0, 1000, 0},
		{0.125, 0, 0},
	} {
		if got := pwrCeiling(tc.rated, tc.ohms); math.Abs(got-tc.want) > 1e-6 {
			t.Errorf("pwrCeiling(%v, %v) = %v, want %v", tc.rated, tc.ohms, got, tc.want)
		}
	}
	// 那三串字是会被抄进单子的：62.5 mW 印成「0 W」等于说这颗不带电，1.44 W 印成
	// 「1440 mW」等于让人以为还有一档 kΩ 的事。
	if got := siText(pwrWatts(5, 1000), "W"); got != "25 mW" {
		t.Errorf("siText of 25 mW = %q", got)
	}
	if got := siText(pwrRatedOf(0), "W"); got != "62.5 mW" {
		t.Errorf("siText of the 0402 rating = %q, want 62.5 mW", got)
	}
	if got := siText(pwrCeiling(0.125, 10000), "V"); got != "35.36 V" {
		t.Errorf("siText of the ceiling = %q, want 35.36 V", got)
	}
}

// 两格各报各的那一句：电压那一格读不出是「不是个正数」，电阻那一格读不出是「不是个阻值」——
// 合成一句就会让人去清那个明明填对了的格子。超额定是第三句，它说的是换封装。
func TestPwrComplain(t *testing.T) {
	o := ResistorPowerToolOptions{Bad: "B", NotOhm: "N", Over: "O"}
	for _, tc := range []struct {
		volt, ohms string
		pkg        int
		want       string
	}{
		{"5", "1k", 2, ""},
		{"5", "100", 4, ""},
		{"", "1k", 2, ""},
		{"5", "", 2, ""},
		{"ab", "1k", 2, "B"},
		{"5", "kk", 2, "N"},
		{"5", "0", 2, "N"},
		{"24", "1k", 0, "O"},
		{"5", "100", 0, "O"},
	} {
		if got := pwrComplain(tc.volt, tc.ohms, tc.pkg, o); got != tc.want {
			t.Errorf("pwrComplain(%q, %q, %d) = %q, want %q", tc.volt, tc.ohms, tc.pkg, got, tc.want)
		}
	}
}

// 面板那一路要钉的是：换封装要三行跟着动（额定、占比、最大电压），而耗散功率那一行不许动——
// 它是那两格的推论，与封装无关。
func TestPwrTool(t *testing.T) {
	volt, ohms, pkg := 5.0, 1000.0, 2
	tt := ui.NewTester(func() {
		ResistorPowerTool("pwr", &volt, &ohms, &pkg, ResistorPowerToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Power dissipated Copy")
	if got := tt.Clipboard(); got != "25 mW" {
		t.Errorf("dissipated = %q, want 5 V across 1 kΩ", got)
	}
	click(t, tt, "Rated power Copy")
	if got := tt.Clipboard(); got != "125 mW" {
		t.Errorf("rated = %q, want the 0805 point", got)
	}
	click(t, tt, "Share of rating Copy")
	if got := tt.Clipboard(); got != "20 %" {
		t.Errorf("share = %q, want a fifth of the rating", got)
	}
	click(t, tt, "Max voltage Copy")
	// 125 mW 在 1 kΩ 上是 √125 = 11.18 V：同一个额定，换成 10 kΩ 就是 35 V，
	// 所以这一行必须跟着阻值动（纯函数那一段已经钉过 10 kΩ 那一头）。
	if got := tt.Clipboard(); got != "11.18 V" {
		t.Errorf("ceiling = %q, want the square root of PR", got)
	}
	// 换到 0402：耗散那一行不动，另外三行跟着降——占比会从 20 % 跳到 40 %，最大电压掉到 7.9 V。
	click(t, tt, "0402")
	if pkg != 0 {
		t.Errorf("host package = %d, want it written back", pkg)
	}
	click(t, tt, "Power dissipated Copy")
	if got := tt.Clipboard(); got != "25 mW" {
		t.Errorf("dissipated = %q after switching package, want it left alone", got)
	}
	click(t, tt, "Rated power Copy")
	if got := tt.Clipboard(); got != "62.5 mW" {
		t.Errorf("rated = %q, want the 0402 point", got)
	}
	click(t, tt, "Share of rating Copy")
	if got := tt.Clipboard(); got != "40 %" {
		t.Errorf("share = %q, want it moved with the rating", got)
	}
	click(t, tt, "Max voltage Copy")
	if got := tt.Clipboard(); got != "7.91 V" {
		t.Errorf("ceiling = %q, want it moved with the rating", got)
	}
	// 把电压抬到 24 V：0.576 W 对 1/16 W，那一句「超了额定」要出来，但四行读数都得留着——
	// 抄单子的人要正好看清超了多少。
	click(t, tt, "Voltage (V)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("24")
	tt.Frame()
	find(t, tt, "above the rated power")
	click(t, tt, "Share of rating Copy")
	if got := tt.Clipboard(); got != "921.6 %" {
		t.Errorf("share = %q, want the overload stated as a number", got)
	}
	// 电阻那一格读不出：报的是「不是阻值」而不是「不是数」，且不许动宿主。
	click(t, tt, "Resistance (Ω)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("kk")
	tt.Frame()
	find(t, tt, "not a resistance (4.7k, 4k7, 10R)")
	if ohms != 1000 {
		t.Errorf("host ohms = %v after a bad draft, want it left alone", ohms)
	}
	// 宿主把阻值换小：四行一起跟上，最大电压也跟着降。
	ohms = 100
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Power dissipated Copy")
	if got := tt.Clipboard(); got != "5.76 W" {
		t.Errorf("dissipated = %q, want 24 V across 100 Ω", got)
	}
	click(t, tt, "Max voltage Copy")
	if got := tt.Clipboard(); got != "2.5 V" {
		t.Errorf("ceiling = %q, want it following the resistance", got)
	}
	// 读数不回写：这一件改值只有那两格与那一排封装。
	if volt != 24 || ohms != 100 || pkg != 0 {
		t.Errorf("host values = %v/%v/%d, want the readings not to write back", volt, ohms, pkg)
	}
}

package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 占空比那一格与另外两格不同：0 % 是一个真的工况（一直关着），不是没填。所以这一格的读法
// 认 0 而挡负数——负数过不了 parseNum 那条口径，也过不了这一条。
func TestPwmParseDuty(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want float64
		ok   bool
	}{
		{"0", 0, true},
		{"25", 25, true},
		{"100", 100, true},
		{"150", 150, true},
		{"3,5", 3.5, true},
		{" 30 ", 30, true},
		{"-5", 0, false},
		{"ab", 0, false},
		{"", 0, false},
		{".", 0, false},
	} {
		got, err := parseDuty(tc.in)
		if tc.ok && err == nil {
			if math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("parseDuty(%q) = %v, want %v", tc.in, got, tc.want)
			}
			continue
		}
		if tc.ok || err == nil {
			t.Errorf("parseDuty(%q) err = %v, want ok=%v", tc.in, err, tc.ok)
		}
	}
}

// 平均电压是这一件的主答：它必须落在 0 到供电之间，越界的占空比不许算成一个更大的电压
// 摆在那儿。三段时长是频率的推论，没填频率就不该有数——1/0 会印出「+Inf s」。
func TestPwmMath(t *testing.T) {
	for _, tc := range []struct {
		volt, duty, want float64
	}{
		{3.3, 25, 0.825},
		{3.3, 100, 3.3},
		{3.3, 0, 0},
		{3.3, 150, 0},
		{3.3, -1, 0},
		{0, 50, 0},
	} {
		if got := pwmVolts(tc.volt, tc.duty); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("pwmVolts(%v, %v) = %v, want %v", tc.volt, tc.duty, got, tc.want)
		}
	}
	if got := pwmPeriod(1000); math.Abs(got-1e-3) > 1e-12 {
		t.Errorf("pwmPeriod(1 kHz) = %v, want 1 ms", got)
	}
	if got := pwmPeriod(0); got != 0 {
		t.Errorf("pwmPeriod(0) = %v, want 0 rather than +Inf", got)
	}
	// 高、低两段要加起来正好是一拍：栅极与续流各吃一头，对不上就是这里少乘了一次占空比。
	if on, off := pwmOn(1000, 25), pwmOff(1000, 25); math.Abs(on+off-1e-3) > 1e-12 {
		t.Errorf("on+off = %v+%v, want one period", on, off)
	}
	if got := pwmOn(1000, 25); math.Abs(got-250e-6) > 1e-12 {
		t.Errorf("pwmOn = %v, want 250 µs", got)
	}
	if got := pwmOff(1000, 100); got != 0 {
		t.Errorf("pwmOff at full duty = %v, want 0", got)
	}
	if got := pwmOff(0, 50); got != 0 {
		t.Errorf("pwmOff without a clock = %v, want 0", got)
	}
	// 那一行摆不摆出来：0 % 要摆（「0 V」是答案），越界与读不出供电才撤。
	for _, tc := range []struct {
		volt, duty float64
		want       bool
	}{
		{3.3, 0, true},
		{3.3, 100, true},
		{3.3, 150, false},
		{0, 50, false},
	} {
		if got := pwmShown(tc.volt, tc.duty); got != tc.want {
			t.Errorf("pwmShown(%v, %v) = %v, want %v", tc.volt, tc.duty, got, tc.want)
		}
	}
}

// 三格里任一格空着都不报：那是还没打字。读不出数是改字，超过 100 % 是改数，两句必须分开——
// 合成一句就会让人去清那个明明填对了的格子。
func TestPwmComplain(t *testing.T) {
	o := PwmToolOptions{Bad: "B", Over: "O"}
	for _, tc := range []struct {
		volt, duty, freq, want string
	}{
		{"12", "25", "1000", ""},
		{"12", "0", "1000", ""},
		{"12", "100", "1000", ""},
		{"", "25", "1000", ""},
		{"12", "", "1000", ""},
		{"ab", "25", "1000", "B"},
		{"12", "ab", "1000", "B"},
		{"12", "150", "1000", "O"},
		{"12", "25", "0", "B"},
		{"12", "25", "ab", "B"},
	} {
		if got := pwmComplain(tc.volt, tc.duty, tc.freq, o); got != tc.want {
			t.Errorf("pwmComplain(%q, %q, %q) = %q, want %q", tc.volt, tc.duty, tc.freq, got, tc.want)
		}
	}
}

// 面板那一路要钉的是：平均电压与三段时长报的是同一次设置，改占空比四行一起跟上，
// 越界时整块撤掉而不是留一个超压的数，以及 0 % 那一档要留着。
func TestPwmTool(t *testing.T) {
	volt, duty, freq := 3.3, 25.0, 1000.0
	tt := ui.NewTester(func() {
		PwmTool("pwm", &volt, &duty, &freq, PwmToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Average (V) Copy")
	if got := tt.Clipboard(); got != "825 mV" {
		t.Errorf("average = %q, want 3.3 V at 25 %%", got)
	}
	click(t, tt, "Period Copy")
	if got := tt.Clipboard(); got != "1 ms" {
		t.Errorf("period = %q, want 1 kHz", got)
	}
	click(t, tt, "On time Copy")
	if got := tt.Clipboard(); got != "250 µs" {
		t.Errorf("on = %q, want a quarter of the period", got)
	}
	click(t, tt, "Off time Copy")
	if got := tt.Clipboard(); got != "750 µs" {
		t.Errorf("off = %q, want the rest of the period", got)
	}
	// 改占空比：四行一起跟着换，抄出一个「3.3 V / 250 µs」这种对不上的组合就是漏了绑定。
	click(t, tt, "Duty (%)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("60")
	tt.Frame()
	if duty != 60 {
		t.Errorf("host duty = %v, want 60", duty)
	}
	click(t, tt, "Average (V) Copy")
	if got := tt.Clipboard(); got != "1.98 V" {
		t.Errorf("average = %q, want 3.3 V at 60 %%", got)
	}
	click(t, tt, "On time Copy")
	if got := tt.Clipboard(); got != "600 µs" {
		t.Errorf("on = %q, want it moved with the average", got)
	}
	// 0 %：那一行不许撤，「0 V」正是这一档的答案；时长里低电平占满一整拍。
	click(t, tt, "Duty (%)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("0")
	tt.Frame()
	click(t, tt, "Average (V) Copy")
	if got := tt.Clipboard(); got != "0 V" {
		t.Errorf("average = %q at zero duty, want 0 V rather than a dropped row", got)
	}
	click(t, tt, "Off time Copy")
	if got := tt.Clipboard(); got != "1 ms" {
		t.Errorf("off = %q at zero duty, want the whole period", got)
	}
	// 越过 100 %：报那一句，且四行一起撤——V×150 % 印出来看着和一个真数一模一样。
	click(t, tt, "Duty (%)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("150")
	tt.Frame()
	find(t, tt, "duty is above 100 %")
	missing(t, tt, "Average (V) Copy")
	missing(t, tt, "Period Copy")
	// 那一格读得出数，所以宿主照收：越界由这一件说，不由这一件替人改字（与回路那件同一口径）。
	if volt != 3.3 || duty != 150 || freq != 1000 {
		t.Errorf("host values = %v/%v/%v, want only the duty written", volt, duty, freq)
	}
	// 宿主把时钟撤成 0：三段时长整块撤掉，平均电压那一行留下——它不依赖频率。
	duty, freq = 50, 0
	tt.Advance(100 * time.Millisecond)
	find(t, tt, "Average (V)")
	missing(t, tt, "Period Copy")
	missing(t, tt, "On time Copy")
	// 读数不回写：这一件改值只有那三格输入。
	if volt != 3.3 || duty != 50 || freq != 0 {
		t.Errorf("host values = %v/%v/%v, want the readings not to write back", volt, duty, freq)
	}
}

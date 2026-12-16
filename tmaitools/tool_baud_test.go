package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 这一件的读数会被抄进分频寄存器，所以差一个都不行：取整方向、分频最小那一档、还有把比例
// 误差摊到整帧末位的那一步——只看百分比说不清哪一帧会出错。
func TestBaudMath(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{0, 16}, {8, 8}, {16, 16}, {32, 32}, {4, 16}, {64, 16},
	} {
		if got := baudOversClamp(tc.in); got != tc.want {
			t.Errorf("baudOversClamp(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	// 下界挡、上界不挡：填 9000 的人会被那句末位偏移说清，悄悄改成 10 才是这一件最不该做的。
	for _, tc := range []struct{ in, want int }{
		{0, 10}, {1, 10}, {-5, 10}, {2, 2}, {10, 10}, {11, 11}, {9000, 9000},
	} {
		if got := baudBitsClamp(tc.in); got != tc.want {
			t.Errorf("baudBitsClamp(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	// 整数分频取最近那一档：向上取整会把 115200 主动降成 57600 那一档去。
	for _, tc := range []struct {
		clock, target float64
		overs         int
		want          int
	}{
		{16, 115200, 16, 9},
		{16, 115200, 8, 17},
		{16, 115200, 32, 4},
		{8, 9600, 16, 52},
		{7.3728, 115200, 16, 4},
		{1, 921600, 16, 1},
		{0, 9600, 16, 0},
		{16, 0, 16, 0},
	} {
		if got := baudDivider(tc.clock, tc.target, tc.overs); got != tc.want {
			t.Errorf("baudDivider(%v, %v, %d) = %d, want %d", tc.clock, tc.target, tc.overs, got, tc.want)
		}
	}
	for _, tc := range []struct {
		clock      float64
		overs, div int
		want       float64
	}{
		{16, 16, 9, 111111.11111111111},
		{7.3728, 16, 4, 115200},
		{16, 16, 0, 0},
		{0, 16, 9, 0},
	} {
		if got := baudActual(tc.clock, tc.overs, tc.div); math.Abs(got-tc.want) > 1e-6 {
			t.Errorf("baudActual(%v, %d, %d) = %v, want %v", tc.clock, tc.overs, tc.div, got, tc.want)
		}
	}
	// 摊到「位」而不是停在百分比：接收器采的是最后一位的中间，那已经是第 bits-0.5 个位边界。
	for _, tc := range []struct {
		err  float64
		bits int
		want float64
	}{
		{2, 10, 0.19},
		{-2, 10, 0.19},
		{8.506944444444445, 10, 0.8081597222},
		{8.506944444444445, 5, 0.3828125},
		{0, 10, 0},
	} {
		if got := baudDrift(tc.err, tc.bits); math.Abs(got-tc.want) > 1e-6 {
			t.Errorf("baudDrift(%v, %d) = %v, want %v", tc.err, tc.bits, got, tc.want)
		}
	}
	if got := baudError(16, 0, 16, 9); got != 0 {
		t.Errorf("baudError with no target = %v, want 0 rather than a divide by zero", got)
	}
}

// 读数是要抄的：115200 不该写成「115200.0」，而 9615.38 里那一位小数正是人要比对的差别。
// 位数那一格只认整数——「1.5」个数据位不存在，把它读成 1 比报一句错更坏。
func TestBaudTexts(t *testing.T) {
	for _, tc := range []struct {
		v    float64
		want string
	}{
		{9600, "9600"}, {2400, "2400"}, {115200, "115200"}, {9615.384615384615, "9615.4"},
		{111111.11111111111, "111111.1"}, {100.04, "100"}, {0, "0"},
	} {
		if got := baudText(tc.v); got != tc.want {
			t.Errorf("baudText(%v) = %q, want %q", tc.v, got, tc.want)
		}
	}
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"", false}, {"  ", false}, {"10", false}, {" 11 ", false}, {"2", false},
		{"ab", true}, {"1.5", true}, {"1e3", true}, {"-", true},
	} {
		if got := baudBitsBad(tc.text); got != tc.want {
			t.Errorf("baudBitsBad(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}

// 面板那一路要钉的是：四行读数报的是同一次计算，换采样档位四行全跟着动，末位偏移过了半个位
// 才说那句换晶振的，以及位数小于 2 时那一格自己被回填成 10。
func TestBaudTool(t *testing.T) {
	clock, target, overs, bits := 16.0, 115200.0, 16, 10
	tt := ui.NewTester(func() {
		BaudTool("baud", &clock, &target, &overs, &bits, BaudToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Divider Copy")
	if got := tt.Clipboard(); got != "9" {
		t.Errorf("divider = %q, want the nearest integer of 8.68", got)
	}
	click(t, tt, "Actual Copy")
	if got := tt.Clipboard(); got != "111111.1" {
		t.Errorf("actual = %q, want 16 MHz over 16×9", got)
	}
	click(t, tt, "Error Copy")
	if got := tt.Clipboard(); got != "-3.549 %" {
		t.Errorf("error = %q, want 111111 against 115200", got)
	}
	click(t, tt, "End-of-frame drift Copy")
	if got := tt.Clipboard(); got != "0.337 bit" {
		t.Errorf("drift = %q, want that error across 9.5 bit times", got)
	}
	missing(t, tt, "the last bit would land past half a bit")
	// 换 8x：分频与实际一起动，误差反倒小了——这正是「只看百分比说不清」那一句。
	click(t, tt, "8x")
	if overs != 8 {
		t.Errorf("host oversampling = %d, want it written back", overs)
	}
	click(t, tt, "Divider Copy")
	if got := tt.Clipboard(); got != "17" {
		t.Errorf("divider = %q, want the nearest integer of 17.36", got)
	}
	click(t, tt, "Actual Copy")
	if got := tt.Clipboard(); got != "117647.1" {
		t.Errorf("actual = %q, want 16 MHz over 8×17", got)
	}
	// 换 32x：那一位分频的余量被放大成半个位以上，红字该在这里出现。
	click(t, tt, "32x")
	click(t, tt, "Divider Copy")
	if got := tt.Clipboard(); got != "4" {
		t.Errorf("divider = %q, want the nearest integer of 4.34", got)
	}
	click(t, tt, "Error Copy")
	if got := tt.Clipboard(); got != "8.507 %" {
		t.Errorf("error = %q, want 125000 against 115200", got)
	}
	find(t, tt, "the last bit would land past half a bit")
	// 帧短到 5 位（起始 + 3 数据 + 停止那类）：同一个误差摊不到半个位，红字该收回去。
	click(t, tt, "Bits per frame")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("5")
	tt.Frame()
	if bits != 5 {
		t.Errorf("host bits = %d, want 5", bits)
	}
	click(t, tt, "End-of-frame drift Copy")
	if got := tt.Clipboard(); got != "0.383 bit" {
		t.Errorf("drift = %q, want that error across 4.5 bit times", got)
	}
	missing(t, tt, "the last bit would land past half a bit")
	// 一位帧不存在：那一格被钳回 10 并回填，人看得见改了什么。
	click(t, tt, "Bits per frame")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("1")
	tt.Frame()
	if bits != 10 {
		t.Errorf("host bits = %d, want a one-bit frame clamped to 10", bits)
	}
	find(t, tt, "the last bit would land past half a bit")
	// 读不出整数的位数：报那句改字的，且不许动宿主。
	click(t, tt, "Bits per frame")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("ab")
	tt.Frame()
	find(t, tt, "not a number above zero")
	if bits != 10 {
		t.Errorf("host bits = %v after a bad draft, want it left alone", bits)
	}
	// 宿主在别处换了目标波特率：那一路没有 OnChange 经过，四行都得由镜像那条 Watch 问出来。
	target = 9600
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Divider Copy")
	if got := tt.Clipboard(); got != "52" {
		t.Errorf("divider = %q after the host changed the target, want 16 MHz over 32×9600", got)
	}
	click(t, tt, "Actual Copy")
	if got := tt.Clipboard(); got != "9615.4" {
		t.Errorf("actual = %q, want 16 MHz over 32×52", got)
	}
	click(t, tt, "Error Copy")
	if got := tt.Clipboard(); got != "0.16 %" {
		t.Errorf("error = %q, want 9615.4 against 9600", got)
	}
	// 读数不回写：这一件改值只有那两格数字与两档选择。
	if clock != 16 || target != 9600 || overs != 32 || bits != 10 {
		t.Errorf("host values = %v/%v/%d/%d, want the readings not to write back", clock, target, overs, bits)
	}
}

// 一颗标准 UART 晶振应该把误差摊成 0：7.3728 MHz 对 115200 的 16x 正好分 4——这一位敲一个数
// （每敲一个过一帧）要验的是打到一半时不许被镜像那条 Watch 打断，敲完恰好落在那颗整数上。
func TestBaudToolTyping(t *testing.T) {
	clock, target, overs, bits := 16.0, 115200.0, 16, 10
	tt := ui.NewTester(func() {
		BaudTool("baudtype", &clock, &target, &overs, &bits, BaudToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Clock (MHz)")
	tt.Key(ui.Cmd, ui.KeyA)
	for _, r := range "7.3728" {
		tt.Type(string(r))
		tt.Frame()
	}
	if clock != 7.3728 {
		t.Errorf("host clock = %v, want 7.3728", clock)
	}
	click(t, tt, "Divider Copy")
	if got := tt.Clipboard(); got != "4" {
		t.Errorf("divider = %q, want the exact quarter", got)
	}
	click(t, tt, "Actual Copy")
	if got := tt.Clipboard(); got != "115200" {
		t.Errorf("actual = %q, want the target itself", got)
	}
	click(t, tt, "Error Copy")
	if got := tt.Clipboard(); got != "0 %" {
		t.Errorf("error = %q, want none at all", got)
	}
	missing(t, tt, "the last bit would land past half a bit")
	// 目标换成 57600：那颗晶振同样整除，分频翻倍而已。
	click(t, tt, "Target (bps)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("57600")
	tt.Frame()
	click(t, tt, "Divider Copy")
	if got := tt.Clipboard(); got != "8" {
		t.Errorf("divider = %q, want 8 for half the rate", got)
	}
	click(t, tt, "Error Copy")
	if got := tt.Clipboard(); got != "0 %" {
		t.Errorf("error = %q, want none at all", got)
	}
}

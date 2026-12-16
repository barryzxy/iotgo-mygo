package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 分段、归类与实际幂次都是会算错的东西，先在纯函数上钉死。
func TestIEEE754Helpers(t *testing.T) {
	if got := math.Float32bits(10); got != 0x41200000 {
		t.Fatalf("10 is %#08X, the fixtures below assume 41200000", got)
	}
	for _, tc := range []struct {
		bits  uint32
		exp   int
		frac  uint32
		power int
		k     IEEEClass
	}{
		{0x00000000, 0, 0, -126, IEEEZero},
		{0x80000000, 0, 0, -126, IEEEZero},
		{0x00000001, 0, 1, -126, IEEESubnormal},
		{0x3F800000, 127, 0, 0, IEEENormal},
		{0x41200000, 130, 0x200000, 3, IEEENormal},
		{0x7F800000, 255, 0, 128, IEEEInfinite},
		{0x7FC00000, 255, 0x400000, 128, IEEENaN},
	} {
		if got := ieeeExp(tc.bits); got != tc.exp {
			t.Errorf("ieeeExp(%#08X) = %d, want %d", tc.bits, got, tc.exp)
		}
		if got := ieeeFrac(tc.bits); got != tc.frac {
			t.Errorf("ieeeFrac(%#08X) = %#X, want %#X", tc.bits, got, tc.frac)
		}
		if got := ieeePower(tc.bits); got != tc.power {
			t.Errorf("ieeePower(%#08X) = %d, want %d", tc.bits, got, tc.power)
		}
		if got := ieeeClass(tc.bits); got != tc.k {
			t.Errorf("ieeeClass(%#08X) = %v, want %v", tc.bits, got, tc.k)
		}
	}
	// 非规格化与零的幂次是 -126 而不是 -127：差这一个数，整段读数集体差一倍。
	if ieeePower(0x00000001) != -126 || ieeePower(0x00800000) != -126 {
		t.Error("subnormal power drifted off -126")
	}
	if ieeeSign(0x80000000) != 1 || ieeeSign(0x41200000) != 0 {
		t.Error("ieeeSign read the wrong bit")
	}
	// 三段的格子名必须互不相同，否则点一格翻的是谁都不知道。
	for _, tc := range []struct {
		bit  int
		want string
	}{
		{31, "Sign"}, {30, "Exp 7"}, {23, "Exp 0"}, {22, "Frac 22"}, {0, "Frac 0"},
	} {
		if got := ieeeRole("Sign", "Exp", "Frac", tc.bit); got != tc.want {
			t.Errorf("ieeeRole(%d) = %q, want %q", tc.bit, got, tc.want)
		}
	}
	if got := fmtFloat(float32(math.Inf(-1))); got != "-Inf" {
		t.Errorf("fmtFloat = %q, want -Inf", got)
	}
	if got := fmtFloat(float32(math.Copysign(0, -1))); got != "-0" {
		t.Errorf("fmtFloat = %q, want the sign of negative zero kept", got)
	}
	if got := IEEEInfinite.String(); got != "infinity" {
		t.Errorf("IEEEClass.String = %q", got)
	}
}

// 点一格翻一位，五行读数抄的是屏上这一份，宿主的浮点数跟着走。
func TestIEEE754Tool(t *testing.T) {
	value := float32(10)
	tt := ui.NewTester(func() {
		IEEE754Tool("ieee", &value, IEEE754ToolOptions{})
	}, 520, 460)
	tt.Advance(300 * time.Millisecond)

	for _, want := range []string{"41200000", "10", "130 (+3)", "200000", "normalized"} {
		find(t, tt, want)
	}
	// 指数的第 0 位就是那 8 位里的最低位：翻它，幂次加一，数值翻倍。
	click(t, tt, "Exp 0")
	if value != 20 {
		t.Errorf("value = %v after flipping the exponent's low bit, want 20", value)
	}
	find(t, tt, "41A00000")
	find(t, tt, "131 (+4)")
	// 符号格一点，整颗数换边——这一格没有编号，它自己就是那一段。
	click(t, tt, "Sign")
	if value != -20 {
		t.Errorf("value = %v after the sign cell, want -20", value)
	}
	click(t, tt, "Hex Copy")
	if got := tt.Clipboard(); got != "C1A00000" {
		t.Errorf("clipboard = %q, want the fresh bits", got)
	}
	click(t, tt, "Clear")
	if value != 0 {
		t.Errorf("value = %v after Clear, want zero", value)
	}
	find(t, tt, "00000000")
	find(t, tt, "zero")
	// 全置是 NaN：它不是「更大的数」，读数那一行得把这句话说出来。
	click(t, tt, "Fill")
	if !math.IsNaN(float64(value)) {
		t.Errorf("value = %v after Fill, want NaN", value)
	}
	find(t, tt, "FFFFFFFF")
	find(t, tt, "NaN")
	// 宿主从别处换了数：格子与五行读数都得跟着重写，这里没有别的事件替它们做。
	value = 4
	tt.Advance(50 * time.Millisecond)
	find(t, tt, "40800000")
	// 打进去的十进制走的是同一串位：-1.5 是 0xBFC00000。
	click(t, tt, "Decimal")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("-1.5")
	tt.Frame()
	if value != -1.5 {
		t.Errorf("value = %v, want -1.5", value)
	}
	find(t, tt, "BFC00000")
	// 读不出来的那串只报，不动位也不动数。
	click(t, tt, "Decimal")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("1.2.3.4")
	tt.Frame()
	if value != -1.5 {
		t.Errorf("value = %v after a bad entry, want it left alone", value)
	}
	find(t, tt, "not a number")
	find(t, tt, "BFC00000")
}

// 分类那句话由宿主说：给就用自己的词，没给才退英文。
func TestIEEE754ToolClassWords(t *testing.T) {
	value := float32(math.Inf(1))
	tt := ui.NewTester(func() {
		IEEE754Tool("ieee", &value, IEEE754ToolOptions{
			FormatClass: func(k IEEEClass) string {
				if k == IEEEInfinite {
					return "无穷"
				}
				return "别的"
			},
		})
	}, 520, 460)
	tt.Advance(300 * time.Millisecond)
	find(t, tt, "无穷")
	missing(t, tt, "infinity")
}

// 摆着一串 NaN 的静页不许索要帧：这一页没有自走的动画，安静下来就该停住。
func TestIEEE754ToolNaNRests(t *testing.T) {
	value := float32(math.NaN())
	tt := ui.NewTester(func() {
		IEEE754Tool("ieee", &value, IEEE754ToolOptions{})
	}, 520, 460)
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Error("a NaN reading keeps asking for frames")
	}
}

// 没有 label 或没有那枚指针，就装不出一个认得的工具。
func TestIEEE754ToolNeeds(t *testing.T) {
	v := float32(1)
	panics(t, "no label", func() { render(func() { IEEE754Tool("", &v, IEEE754ToolOptions{}) }) })
	panics(t, "no value", func() { render(func() { IEEE754Tool("ieee", nil, IEEE754ToolOptions{}) }) })
}

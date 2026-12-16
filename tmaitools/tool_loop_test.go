package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 4-20 mA 这一件的全部价值在于把 0 mA 与 4 mA 分开：读法若照抄限流那两件的「只收正数」，
// 断线这个最该被算出来的情形就进不了式子。
func TestLoopRead(t *testing.T) {
	for _, tc := range []struct {
		text string
		want float64
		bad  bool
	}{
		{text: "12", want: 12},
		{text: "-40", want: -40},
		{text: "0", want: 0},
		{text: "+3", want: 3},
		{text: "1,5", want: 1.5},
		{text: " 7 ", want: 7},
		{text: "", bad: true},
		{text: "-", bad: true},
		{text: ".", bad: true},
		{text: "ab", bad: true},
		{text: "nan", bad: true},
		{text: "Inf", bad: true},
		{text: "1e999", bad: true},
	} {
		got, err := parseSigned(tc.text)
		if tc.bad {
			if err == nil {
				t.Errorf("parseSigned(%q) = %v, want an error", tc.text, got)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("parseSigned(%q) = %v (%v), want %v", tc.text, got, err, tc.want)
		}
	}
}

// 量程两端要外推而不是裁到 0-100：现场看到的正是「-12 %」那种数，裁掉它就把断线说成了零点。
func TestLoopSpan(t *testing.T) {
	for _, tc := range []struct {
		mA, want float64
	}{
		{4, 0}, {20, 100}, {12, 50}, {0, -25}, {3.6, -2.5}, {21, 106.25}, {-4, -50},
	} {
		if got := loopSpan(tc.mA); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("loopSpan(%v) = %v, want %v", tc.mA, got, tc.want)
		}
	}
	for _, tc := range []struct {
		low, high, mA float64
		want          float64
		bad           bool
	}{
		{0, 100, 12, 50, false},
		{0, 100, 4, 0, false},
		{0, 100, 20, 100, false},
		{0, 100, 0, -25, false},
		{-40, 40, 20, 40, false},
		{-40, 40, 12, 0, false},
		{5, 5, 12, 0, true},
	} {
		got, err := loopValue(tc.low, tc.high, tc.mA)
		if tc.bad {
			if err == nil {
				t.Errorf("loopValue(%v, %v, %v) = %v, want an error", tc.low, tc.high, tc.mA, got)
			}
			continue
		}
		if err != nil || math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("loopValue(%v, %v, %v) = %v (%v), want %v", tc.low, tc.high, tc.mA, got, err, tc.want)
		}
	}
	// 250 Ω 配 4-20 mA 就是标准的 1-5 V：这一行是手上只有万用表时唯一的读回路办法。
	for _, tc := range []struct {
		mA, burden, want float64
	}{
		{20, 250, 5}, {4, 250, 1}, {12, 250, 3}, {-4, 250, -1}, {0, 250, 0}, {12, 0, 0},
	} {
		if got := loopVolts(tc.mA, tc.burden); got != tc.want {
			t.Errorf("loopVolts(%v, %v) = %v, want %v", tc.mA, tc.burden, got, tc.want)
		}
	}
}

// 两条判据取 3.6 与 21 而不是 4 与 20：真表在两端都留了余量，一个 3.9 mA 的读数是「低得可疑」
// 而不是「断了」——用整数会把一堆正常表判成故障。
func TestLoopFault(t *testing.T) {
	for _, tc := range []struct {
		mA   float64
		want int
	}{
		{0, -1}, {-2, -1}, {3.59, -1}, {3.6, 0}, {4, 0}, {12, 0}, {20, 0}, {21, 0}, {21.5, 1},
	} {
		if got := loopFault(tc.mA); got != tc.want {
			t.Errorf("loopFault(%v) = %d, want %d", tc.mA, got, tc.want)
		}
	}
}

// 四句话各指一处：Bad 改框里的字，Same 改量程那两格，Open 与 Full 说的是这一回路本身——
// 去查表还是查线。量程相同那一条排在故障之前，因为那时候百分比摊开来毫无意义，说「像断线」
// 是在指错地方。
func TestLoopComplain(t *testing.T) {
	o := LoopToolOptions{Bad: "B", Same: "S", Open: "O", Full: "F"}
	for _, tc := range []struct {
		low, high, current, burden string
		want                       string
	}{
		{"0", "100", "12", "250", ""},
		{"0", "100", "3.6", "250", ""},
		{"", "", "", "", ""},
		{"0", "100", "", "", ""},
		{"0", "100", "12", "", ""},
		{"0", "100", "0", "", "O"},
		{"-40", "40", "-40", "", "O"},
		{"0", "100", "22", "", "F"},
		{"0", "0", "12", "", "S"},
		{"ab", "0", "12", "", "B"},
		{"0", "ab", "12", "", "B"},
		{"0", "100", "ab", "250", "B"},
		{"0", "100", "12", "ab", "B"},
		{"0", "100", "12", "0", "B"},
	} {
		got := loopComplain(tc.low, tc.high, tc.current, tc.burden, o)
		if got != tc.want {
			t.Errorf("loopComplain(%q, %q, %q, %q) = %q, want %q",
				tc.low, tc.high, tc.current, tc.burden, got, tc.want)
		}
	}
}

// 面板那一路要钉的是：三行读数报的是同一次计算，取样电阻读不出正数时那一行整条撤掉，
// 量程两端相同是三行一起撤而不是给个常数，以及宿主在别处改数时读数跟上。
func TestLoopTool(t *testing.T) {
	low, high, current, burden := 0.0, 100.0, 12.0, 250.0
	tt := ui.NewTester(func() {
		LoopTool("loop", &low, &high, &current, &burden, LoopToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Engineering Copy")
	if got := tt.Clipboard(); got != "50" {
		t.Errorf("engineering = %q, want 12 mA at half scale", got)
	}
	click(t, tt, "Span Copy")
	if got := tt.Clipboard(); got != "50 %" {
		t.Errorf("span = %q, want half of the 16 mA", got)
	}
	click(t, tt, "Shunt (V) Copy")
	if got := tt.Clipboard(); got != "3 V" {
		t.Errorf("shunt = %q, want 12 mA across 250 Ω", got)
	}
	// 读到 3 mA：量程外推成负数，而不是裁成 0 ——那正是断线的样子。
	click(t, tt, "Loop (mA)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("3")
	tt.Frame()
	find(t, tt, "below 3.6 mA, the loop reads as open")
	click(t, tt, "Engineering Copy")
	if got := tt.Clipboard(); got != "-6.25" {
		t.Errorf("engineering = %q, want it extrapolated below the range low", got)
	}
	click(t, tt, "Span Copy")
	if got := tt.Clipboard(); got != "-6.25 %" {
		t.Errorf("span = %q, want it negative rather than clamped", got)
	}
	click(t, tt, "Shunt (V) Copy")
	if got := tt.Clipboard(); got != "750 mV" {
		t.Errorf("shunt = %q, want 3 mA across 250 Ω", got)
	}
	// 正好 3.6 mA 是判据的下沿，不该报断线；那一行的数照旧外推。
	click(t, tt, "Loop (mA)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("3.6")
	tt.Frame()
	missing(t, tt, "below 3.6 mA, the loop reads as open")
	click(t, tt, "Span Copy")
	if got := tt.Clipboard(); got != "-2.5 %" {
		t.Errorf("span = %q, want 3.6 mA to sit 2.5 %% under the zero", got)
	}
	// 越过 21 mA：换成那句超量程。
	click(t, tt, "Loop (mA)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("22")
	tt.Frame()
	find(t, tt, "above 21 mA, the loop is past full scale")
	click(t, tt, "Engineering Copy")
	if got := tt.Clipboard(); got != "112.5" {
		t.Errorf("engineering = %q, want 112.5 past the range high", got)
	}
	// 读不出数的草稿：报那句改字的，且不许动宿主。
	click(t, tt, "Loop (mA)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("ab")
	tt.Frame()
	find(t, tt, "not a number")
	if current != 22 {
		t.Errorf("host current = %v after a bad draft, want it left alone", current)
	}
	// 取样电阻撤成 0：那一行整条撤掉，而不是报 0 V（0 V 是「回路没电流」）。
	burden = 0
	tt.Advance(100 * time.Millisecond)
	missing(t, tt, "Shunt (V) Copy")
	click(t, tt, "Engineering Copy")
	if got := tt.Clipboard(); got != "112.5" {
		t.Errorf("engineering = %q after the shunt went away, want the other rows intact", got)
	}
	// 宿主换上一颗 100 Ω：只剩那一行跟着动。
	burden = 100
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Shunt (V) Copy")
	if got := tt.Clipboard(); got != "2.2 V" {
		t.Errorf("shunt = %q, want 22 mA across 100 Ω", got)
	}
	// 量程两端相同：摊出来的工程量是个常数，三行一起撤掉比留着骗人诚实。
	high = 0
	tt.Advance(100 * time.Millisecond)
	missing(t, tt, "Engineering Copy")
	missing(t, tt, "Span Copy")
	missing(t, tt, "Shunt (V) Copy")
	// 读数不回写：这一件改值只有那四格输入。
	if low != 0 || high != 0 || current != 22 || burden != 100 {
		t.Errorf("host values = %v/%v/%v/%v, want the readings not to write back", low, high, current, burden)
	}
}

// 一位一位敲一个数（每敲一个过一帧，那才是真人的节奏）：量程那两格要收负数，敲 "-40" 的
// 路上 "-" 单独存在过一瞬间，那一瞬间不许把已经算好的读数打断。
func TestLoopToolTyping(t *testing.T) {
	low, high, current, burden := 0.0, 100.0, 12.0, 250.0
	tt := ui.NewTester(func() {
		LoopTool("looptype", &low, &high, &current, &burden, LoopToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Range low")
	tt.Key(ui.Cmd, ui.KeyA)
	for _, r := range "-40" {
		tt.Type(string(r))
		tt.Frame()
	}
	if low != -40 {
		t.Errorf("host low = %v, want -40 read as a negative range low", low)
	}
	click(t, tt, "Range high")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("40")
	tt.Frame()
	if high != 40 {
		t.Errorf("host high = %v, want 40", high)
	}
	// -40..40 之间读到 12 mA：那正好是量程零点，两格都负过又回到正数不该算错。
	click(t, tt, "Engineering Copy")
	if got := tt.Clipboard(); got != "0" {
		t.Errorf("engineering = %q, want the zero the range was built around", got)
	}
	// 取样电阻那一格认「250」也认「1k」：那是手上那颗电阻，不是量出来的电压。
	click(t, tt, "Shunt (Ω)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("1k")
	tt.Frame()
	if burden != 1000 {
		t.Errorf("host shunt = %v, want 1k read as a resistance", burden)
	}
	click(t, tt, "Shunt (V) Copy")
	if got := tt.Clipboard(); got != "12 V" {
		t.Errorf("shunt = %q, want 12 mA across 1 kΩ", got)
	}
}

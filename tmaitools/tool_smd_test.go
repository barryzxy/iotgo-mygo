package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 一格要同时吃丝印码与阻值两种写法，而这一件最贵的错是把量级猜错：猜错量级的面板给出的
// 答复看着完全正经，人却是照它去订货的。
func TestSmdOhms(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want float64
	}{
		{"472", 4700},
		{"4721", 4720},
		{"4701", 4700},
		{"103", 10000},
		{"220", 22},
		{"100", 10},
		{"4R7", 4.7},
		{"R47", 0.47},
		{"0R47", 0.47},
		{"10R", 10},
		{"4k7", 4700},
		// 全零的四种印法都是跳线，读成 0 而不是「读不出」。
		{"0", 0},
		{"000", 0},
		{"0000", 0},
		{" 472 ", 4700},
	} {
		got, err := smdOhms(tc.in)
		if err != nil {
			t.Errorf("smdOhms(%q) = %v, want %v", tc.in, err, tc.want)
			continue
		}
		if got != tc.want {
			t.Errorf("smdOhms(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	// EIA-96（两位数字加一个字母）与五位码都不读：01A 在 EIA-96 上是 100 Ω，
	// 猜成 1 Ω 或 10 Ω 都只是错得不同，报错才是对的答复。
	for _, bad := range []string{"", "01A", "68C", "47210", "abc"} {
		if _, err := smdOhms(bad); err == nil {
			t.Errorf("smdOhms(%q) = no error, want it refused", bad)
		}
	}
}

// 反方向要钉的是「写不出来就回空串」：把 4.73 k 四舍五入成 472 印上去，人手上那颗就再也
// 对不上这一行——空串是这一件唯一诚实的答复。
func TestSmdMark(t *testing.T) {
	for _, tc := range []struct {
		v    float64
		sig  int
		want string
	}{
		{4700, 2, "472"},
		{4700, 3, "4701"},
		{4730, 3, "4731"},
		{22, 2, "220"},
		{10, 2, "100"},
		{10000, 2, "103"},
		{1000, 3, "1001"},
		{0, 2, "000"},
		{0, 3, "0000"},
		// 倍率是负的：4.7 Ω 只能印 4R7，摆不出数字码。
		{4.7, 2, ""},
		{4.7, 3, ""},
		{0.47, 2, ""},
		{4730, 2, ""},
		{100e9, 2, ""},
		{-1, 2, ""},
	} {
		if got := smdMark(tc.v, tc.sig); got != tc.want {
			t.Errorf("smdMark(%v, %d) = %q, want %q", tc.v, tc.sig, got, tc.want)
		}
	}
	// 写出去的码要能被读回来：这一件两头都在用，回读不上就是自己骗自己。
	for _, v := range []float64{10, 22, 100, 4700, 10000, 470000, 1e6} {
		code := smdMark(v, 2)
		if code == "" {
			t.Errorf("smdMark(%v, 2) = empty, want a code", v)
			continue
		}
		if got, err := smdOhms(code); err != nil || got != v {
			t.Errorf("smdOhms(%q) = %v, %v, want %v back", code, got, err, v)
		}
	}
}

// R 记法是三位数字码装不下那一段的唯一写法，所以 0.047 与 47 两头都得给得出，
// 而 100 Ω 往上不给——那一段人人印数字码。
func TestSmdR(t *testing.T) {
	for _, tc := range []struct {
		v    float64
		want string
	}{
		{4.7, "4R7"},
		{0.47, "R47"},
		{0.047, "R047"},
		{1, "1R0"},
		{22, "22R0"},
		{10, "10R0"},
		{4700, ""},
		{100, ""},
		{0, ""},
	} {
		if got := smdR(tc.v); got != tc.want {
			t.Errorf("smdR(%v) = %q, want %q", tc.v, got, tc.want)
		}
	}
	// R 那串要能读回同一个数：这一行是要抄到料盘标签上的。
	for _, mark := range []string{"4R7", "R47", "1R0", "22R0"} {
		v, _ := smdOhms(mark)
		if got := smdR(v); got != mark {
			t.Errorf("smdR(%v from %q) = %q, want it back", v, mark, got)
		}
	}
}

// 面板要钉的是三件事：一行读数的复制内容、装不下的那几行必须消失（摆两行空白会教人
// 以为三位码也能表示小数），以及这一件一个字都不往宿主那串码里写。
func TestSmdCodeTool(t *testing.T) {
	code := "472"
	tt := ui.NewTester(func() {
		SmdCodeTool("smd", &code, SmdCodeToolOptions{})
	}, 520, 560)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Resistance Copy")
	if got := tt.Clipboard(); got != "4.7 kΩ" {
		t.Errorf("resistance = %q, want 4.7 kΩ", got)
	}
	click(t, tt, "3 digit Copy")
	if got := tt.Clipboard(); got != "472" {
		t.Errorf("three digit = %q, want 472", got)
	}
	click(t, tt, "4 digit Copy")
	if got := tt.Clipboard(); got != "4701" {
		t.Errorf("four digit = %q, want 4701", got)
	}
	// 4.7 k 没有 R 写法：那一行整行撤掉，而不是画一个「4700R」。
	missing(t, tt, "R marking Copy")

	// 反过来打一个阻值：数字码没有的那一档由 R 顶上，两位三位那两行收起。
	click(t, tt, "SMD code")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("4R7")
	tt.Frame()
	click(t, tt, "R marking Copy")
	if got := tt.Clipboard(); got != "4R7" {
		t.Errorf("R marking = %q, want 4R7 back", got)
	}
	missing(t, tt, "3 digit Copy")
	missing(t, tt, "4 digit Copy")

	// 认不得的串报一句，且四行一起撤：半排读数比不排更像真数。
	click(t, tt, "SMD code")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("01A")
	tt.Frame()
	find(t, tt, "not a code (472, 4R7, 000)")
	missing(t, tt, "Resistance Copy")
	if code != "01A" {
		t.Errorf("host code = %q, want the typed text kept", code)
	}

	// 跳线：读成 0 Ω 而不是「读不出」，两种数字码都给得出。
	code = "000"
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Resistance Copy")
	if got := tt.Clipboard(); got != "0 Ω" {
		t.Errorf("jumper = %q, want 0 Ω", got)
	}
	click(t, tt, "4 digit Copy")
	if got := tt.Clipboard(); got != "0000" {
		t.Errorf("jumper four digit = %q, want 0000", got)
	}
	missing(t, tt, "R marking Copy")
	if code != "000" {
		t.Errorf("host code = %q, want the readings not to write back", code)
	}
}

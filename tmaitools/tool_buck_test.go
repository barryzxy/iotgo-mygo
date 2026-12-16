package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 那三挡纹波必须收在 20/30/40 之内：认不得的数退回 30，否则宿主顶着一个「300」而一排钮
// 一颗都没亮，而 300 % 的纹波会算出一颗小十倍的电感，看着完全像个正常值。
func TestBuckRippleClamp(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{20, 20}, {30, 30}, {40, 40}, {0, 30}, {25, 30}, {100, 30}, {-5, 30},
	} {
		if got := bkRippleClamp(tc.in); got != tc.want {
			t.Errorf("bkRippleClamp(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

// 那条主式最容易错的是频率的量级：式子里的 f 是赫兹，而格子里填的是 kHz。少乘那一千会
// 算出一颗大一千倍的电感，而它看着像个正常值。Vin 必须高过 Vout，否则分子为零或为负。
func TestBuckMath(t *testing.T) {
	for _, tc := range []struct {
		vin, vout, want float64
	}{
		{12, 5, 5.0 / 12}, {5, 3.3, 0.66}, {12, 12, 1}, {0, 5, math.NaN()}, {12, 0, math.NaN()},
	} {
		got := bkDuty(tc.vin, tc.vout)
		if math.IsNaN(tc.want) != math.IsNaN(got) || (!math.IsNaN(tc.want) && math.Abs(got-tc.want) > 1e-9) {
			t.Errorf("bkDuty(%v, %v) = %v, want %v", tc.vin, tc.vout, got, tc.want)
		}
	}
	for _, tc := range []struct {
		iout float64
		pct  int
		want float64
	}{
		{1, 30, 0.3}, {2, 20, 0.4}, {0.5, 40, 0.2}, {0, 30, math.NaN()}, {1, 0, math.NaN()},
	} {
		got := bkRipple(tc.iout, tc.pct)
		if math.IsNaN(tc.want) != math.IsNaN(got) || (!math.IsNaN(tc.want) && math.Abs(got-tc.want) > 1e-9) {
			t.Errorf("bkRipple(%v, %v) = %v, want %v", tc.iout, tc.pct, got, tc.want)
		}
	}
	for _, tc := range []struct {
		vin, vout, iout, khz float64
		pct                  int
		want                 float64
	}{
		{12, 5, 1, 500, 30, 1.944444e-5}, {12, 5, 1, 500, 20, 2.916667e-5},
		{12, 5, 2, 500, 20, 1.458333e-5}, {24, 12, 1, 300, 30, 6.666667e-5},
		{5, 12, 1, 500, 30, math.NaN()}, {12, 12, 1, 500, 30, math.NaN()},
		{12, 5, 1, 0, 30, math.NaN()}, {12, 5, 0, 500, 30, math.NaN()},
		{12, 5, 1, 500, 0, math.NaN()},
	} {
		got := bkHenry(tc.vin, tc.vout, tc.iout, tc.khz, tc.pct)
		if math.IsNaN(tc.want) != math.IsNaN(got) || (!math.IsNaN(tc.want) && math.Abs(got-tc.want) > 1e-9) {
			t.Errorf("bkHenry(%v, %v, %v, %v, %v) = %v, want %v",
				tc.vin, tc.vout, tc.iout, tc.khz, tc.pct, got, tc.want)
		}
	}
	// 峰值是拿去比饱和电流的那个数，不是负载电流：漏掉 ΔIL/2 会挑到一颗在纹波顶上刚好饱和的磁芯。
	for _, tc := range []struct {
		iout, dil, want float64
	}{
		{1, 0.3, 1.15}, {2, 0.4, 2.2}, {0.5, 0.2, 0.6}, {0, 0.3, math.NaN()}, {1, math.NaN(), math.NaN()},
	} {
		got := bkPeak(tc.iout, tc.dil)
		if math.IsNaN(tc.want) != math.IsNaN(got) || (!math.IsNaN(tc.want) && math.Abs(got-tc.want) > 1e-9) {
			t.Errorf("bkPeak(%v, %v) = %v, want %v", tc.iout, tc.dil, got, tc.want)
		}
	}
}

// 四格先问读不读得出数，再问输入高没高过输出：那一格才打到一半时可能读成 0，这时候说
// 「输入没高过输出」是把人往那两格的大小关系上支走，而该说的只有「这格读不出一个数」。
func TestBuckComplain(t *testing.T) {
	o := BuckToolOptions{Bad: "B", Under: "U"}
	for _, tc := range []struct {
		vin, vout, iout, khz, want string
	}{
		{"12", "5", "1", "500", ""},
		{"12", "5", "1", "5x", "B"},
		{"ab", "5", "1", "500", "B"},
		{"12", "5", "-1", "500", "B"},
		{"12", "0", "1", "500", "B"},
		{"", "5", "1", "500", ""},
		{"12", "", "1", "500", ""},
		{"12", "5", "", "500", ""},
		{"12", "5", "1", "", ""},
		{"5", "12", "1", "500", "U"},
		{"12", "12", "1", "500", "U"},
	} {
		if got := bkComplain(tc.vin, tc.vout, tc.iout, tc.khz, o); got != tc.want {
			t.Errorf("bkComplain(%q, %q, %q, %q) = %q, want %q",
				tc.vin, tc.vout, tc.iout, tc.khz, got, tc.want)
		}
	}
}

// 面板那一路要钉的是换纹波挡会连着改三行读数、升压那一种接法要整块撤掉读数而不是印一个
// 负的亨利率，以及坏草稿不许把已有的读数抹掉——挑电感的人正看着那一行。
func TestBuckTool(t *testing.T) {
	vin, vout, iout, freq, ripple := 12.0, 5.0, 1.0, 500.0, 30
	tt := ui.NewTester(func() {
		BuckTool("buck", &vin, &vout, &iout, &freq, &ripple, BuckToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Duty cycle Copy")
	if got := tt.Clipboard(); got != "41.67 %" {
		t.Errorf("duty = %q, want five over twelve written as a percentage", got)
	}
	click(t, tt, "Inductance Copy")
	if got := tt.Clipboard(); got != "19.44 µH" {
		t.Errorf("inductance = %q, want the kHz multiplied into hertz", got)
	}
	click(t, tt, "Ripple current Copy")
	if got := tt.Clipboard(); got != "300 mA" {
		t.Errorf("ripple = %q, want thirty percent of the amp load", got)
	}
	click(t, tt, "Peak current Copy")
	if got := tt.Clipboard(); got != "1.15 A" {
		t.Errorf("peak = %q, want the load plus half the ripple", got)
	}
	// 纹波收到 20 %：电感要放大一半，峰值反而降下来——那一挡不是越松越好的。
	click(t, tt, "20")
	if ripple != 20 {
		t.Errorf("host ripple = %v, want the picker to write back", ripple)
	}
	click(t, tt, "Inductance Copy")
	if got := tt.Clipboard(); got != "29.17 µH" {
		t.Errorf("inductance = %q, want a bigger coil for a tighter ripple", got)
	}
	// 负载电流那一格打到一半：报的是「读不出一个正数」，宿主不动，四行留着。
	click(t, tt, "Load current (A)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("1x")
	tt.Frame()
	find(t, tt, "not a number above zero")
	if iout != 1 {
		t.Errorf("host load = %v after a bad draft, want it left alone", iout)
	}
	click(t, tt, "Peak current Copy")
	if got := tt.Clipboard(); got != "1.1 A" {
		t.Errorf("peak = %q after a bad draft, want it left alone", got)
	}
	// 修成两安：纹波与峰值都跟着涨，电感则小到十四亨的微倍数。
	// 再点一次那一格：刚按过复制钮，焦点不在输入框上。
	click(t, tt, "Load current (A)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("2")
	tt.Frame()
	if iout != 2 {
		t.Errorf("host load = %v, want the draft written back", iout)
	}
	click(t, tt, "Inductance Copy")
	if got := tt.Clipboard(); got != "14.58 µH" {
		t.Errorf("inductance = %q, want it halved by the doubled load", got)
	}
	click(t, tt, "Peak current Copy")
	if got := tt.Clipboard(); got != "2.2 A" {
		t.Errorf("peak = %q, want the load plus half of four hundred milliamps", got)
	}
	// 输入敲成 4 伏，低于输出的 5 伏：那不是降压，四行一起撤掉并说清是哪一格的大小关系错了。
	click(t, tt, "Input voltage (V)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("4")
	tt.Frame()
	find(t, tt, "input is not above the output")
	missing(t, tt, "Inductance Copy")
	missing(t, tt, "Duty cycle Copy")
	// 宿主在别处把输出降到 3.3：面板跟上，且不能把「4」以外的字留在框里冒充规范形态。
	vout = 3.3
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Inductance Copy")
	if got := tt.Clipboard(); got != "2.89 µH" {
		t.Errorf("inductance = %q, want the host's 3.3 V used", got)
	}
	click(t, tt, "Duty cycle Copy")
	if got := tt.Clipboard(); got != "82.5 %" {
		t.Errorf("duty = %q, want it measured against the 4 V input", got)
	}
	// 读数不回写：这一件改值只有那四格与那一排挡。
	if vin != 4 || vout != 3.3 || iout != 2 || freq != 500 || ripple != 20 {
		t.Errorf("host = %v/%v/%v/%v/%v, want the readings not to write back",
			vin, vout, iout, freq, ripple)
	}
}

// 缺 label 或漏绑一个指针会让面板安静地什么都不算，所以在装配期就 panic。认不得的纹波挡
// 退回 30 %，并把夹好的数写回宿主。
func TestBuckToolGuards(t *testing.T) {
	vin, vout, iout, freq, ripple := 12.0, 5.0, 1.0, 500.0, 30
	panics(t, "BuckTool without a label", func() {
		render(func() { BuckTool("", &vin, &vout, &iout, &freq, &ripple, BuckToolOptions{}) })
	})
	panics(t, "BuckTool without a bound pointer", func() {
		render(func() { BuckTool("buck", &vin, &vout, nil, &freq, &ripple, BuckToolOptions{}) })
	})
	ripple = 99
	tt := ui.NewTester(func() {
		BuckTool("buck", &vin, &vout, &iout, &freq, &ripple, BuckToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)
	if ripple != 30 {
		t.Errorf("host ripple = %v, want an unknown step clamped to 30", ripple)
	}
	click(t, tt, "Ripple current Copy")
	if got := tt.Clipboard(); got != "300 mA" {
		t.Errorf("ripple = %q, want the clamped step used", got)
	}
}

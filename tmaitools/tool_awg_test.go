package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 宿主存的号未必在表上——13 号买不到但图纸上会出现，越界的 0 与 40 更要有个落点：
// 就近收，两档同样近时报粗的那一档，因为按细了买是发热，按粗了买只是贵。
func TestAwgSnap(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{26, 26}, {6, 6}, {13, 12}, {15, 14}, {20, 20}, {0, 6}, {40, 26}, {-4, 6},
	} {
		if got := awgSnap(tc.in); got != tc.want {
			t.Errorf("awgSnap(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	// 公制那一列同样就近报粗：2.0 落在 1.5 与 2.5 正中间，报 1.5 就是让人买细一寸。
	for _, tc := range []struct{ in, want float64 }{
		{0.25, 0.3}, {2.0, 2.5}, {13.3, 16}, {0.13, 0.2}, {5.26, 6}, {60, 25},
	} {
		if got := awgMetric(tc.in); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("awgMetric(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

// 整件只有那一个公式，所以线径与截面必须自己咬合：号差六档直径翻倍，号差三档电阻翻倍——
// 那两条是线规表上人人会背的口径，指数写错一位就露馅。
func TestAwgMath(t *testing.T) {
	for _, tc := range []struct {
		n      int
		dia    float64
		area   float64
		mils   float64
		perMet float64
	}{
		{26, 0.405, 0.129, 254.1, 0.1339},
		{24, 0.511, 0.205, 404.0, 0.0842},
		{14, 1.628, 2.081, 4107, 0.00829},
		{10, 2.588, 5.261, 10380, 0.00328},
		{6, 4.115, 13.30, 26250, 0.00130},
	} {
		if got := awgDiameter(tc.n); math.Abs(got-tc.dia) > 2e-3 {
			t.Errorf("awgDiameter(%d) = %v, want %v", tc.n, got, tc.dia)
		}
		if got := awgArea(tc.n); math.Abs(got-tc.area) > 2e-2 {
			t.Errorf("awgArea(%d) = %v, want %v", tc.n, got, tc.area)
		}
		if got := awgMils(tc.n); math.Abs(got-tc.mils) > 15 {
			t.Errorf("awgMils(%d) = %v, want %v", tc.n, got, tc.mils)
		}
		if got := awgPerMetre(tc.n); math.Abs(got-tc.perMet) > 2e-5 {
			t.Errorf("awgPerMetre(%d) = %v, want %v", tc.n, got, tc.perMet)
		}
	}
	if got, want := awgDiameter(14), 2*awgDiameter(20); math.Abs(got-want)/want > 0.005 {
		t.Errorf("diameter ratio over six sizes = %v, want the factor two", got/want)
	}
	// 号数往细走三档、电阻翻一倍：17 号每米是 14 号的两倍。写成四倍就是把直径的
	// 平方关系当成号数的关系了。
	if got, want := awgPerMetre(17), 2*awgPerMetre(14); math.Abs(got-want)/want > 0.005 {
		t.Errorf("resistance ratio over three sizes = %v, want the factor two", got/want)
	}
}

// 面板那一路要钉的是：换号要五行一起跟上，而且这一件没有输入框，改的只有宿主那一个号。
func TestAwgTool(t *testing.T) {
	size := 24
	tt := ui.NewTester(func() { AwgTool("awg", &size, AwgToolOptions{}) }, 560, 520)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Wire diameter Copy")
	if got := tt.Clipboard(); got != "0.51 mm" {
		t.Errorf("diameter = %q, want the 24 gauge point", got)
	}
	click(t, tt, "Cross section Copy")
	if got := tt.Clipboard(); got != "0.2 mm²" {
		t.Errorf("section = %q, want 0.2 mm²", got)
	}
	click(t, tt, "Nearest metric Copy")
	if got := tt.Clipboard(); got != "0.2 mm²" {
		t.Errorf("metric = %q, want the same column read coarsely", got)
	}
	// 换到 14 号：截面、圆密耳、每米电阻、公制那一挡全跟着走，一个不留旧的。
	click(t, tt, "14")
	if size != 14 {
		t.Errorf("host size = %d, want it written back", size)
	}
	click(t, tt, "Cross section Copy")
	if got := tt.Clipboard(); got != "2.08 mm²" {
		t.Errorf("section = %q, want 14 gauge to be about 2 square mm", got)
	}
	click(t, tt, "Circular mils Copy")
	if got := tt.Clipboard(); got != "4.11 kcmil" {
		t.Errorf("circular mils = %q, want the table's 4110", got)
	}
	click(t, tt, "Resistance per m Copy")
	if got := tt.Clipboard(); got != "8.29 mΩ" {
		t.Errorf("per metre = %q, want the table's 8.29 milliohm", got)
	}
	click(t, tt, "Nearest metric Copy")
	if got := tt.Clipboard(); got != "2.5 mm²" {
		t.Errorf("metric = %q, want 2.5 rather than the undersized 1.5", got)
	}
	// 宿主自己把号换粗：五行跟着换，这一件没有别的态。
	size = 10
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Wire diameter Copy")
	if got := tt.Clipboard(); got != "2.59 mm" {
		t.Errorf("diameter = %q, want the 10 gauge point", got)
	}
}

// 认不得的号在装配那一轮就被就近收了：面板上不许出现「钮没亮但读数是 13 号」那种半吊子。
func TestAwgToolSnaps(t *testing.T) {
	size := 13
	tt := ui.NewTester(func() {
		AwgTool("awg", &size, AwgToolOptions{Hint: "copper at 20 degrees"})
	}, 560, 520)
	tt.Advance(300 * time.Millisecond)
	if size != 12 {
		t.Errorf("host size = %d, want it snapped to the thicker neighbour", size)
	}
	find(t, tt, "copper at 20 degrees")
	click(t, tt, "Cross section Copy")
	if got := tt.Clipboard(); got != "3.31 mm²" {
		t.Errorf("section = %q, want the 12 gauge area", got)
	}
	// 缺参就 panic：一根绑定的指针都没有，这一件无从算起（与各件同一条口径）。
	panics(t, "AwgTool without a label", func() { render(func() { AwgTool("", &size, AwgToolOptions{}) }) })
	panics(t, "AwgTool without a bound pointer", func() {
		render(func() { AwgTool("awg", nil, AwgToolOptions{}) })
	})
}

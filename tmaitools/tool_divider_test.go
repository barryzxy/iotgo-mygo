package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 分压那条式子是会被抄进代码的：把下臂算成上臂（6 V 变 6 V 看不出，10k/15k 就成了 3 V 与
// 1 V 的差别），或者把「满量程留空」当成「满量程是 0」，抄下去的就是一个永远读不满的 ADC。
func TestDividerMath(t *testing.T) {
	for _, tc := range []struct {
		vin, top, bottom, want float64
		bad                    bool
	}{
		{10, 30000, 10000, 2.5, false},
		{10, 15000, 5000, 2.5, false},
		{12, 10000, 10000, 6, false},
		{3.3, 4700, 10000, 2.2448979591836735, false},
		{0, 1000, 1000, 0, true},
		{12, 0, 1000, 0, true},
		{12, 1000, 0, 0, true},
		{-12, 1000, 1000, 0, true},
	} {
		got, err := divVolts(tc.vin, tc.top, tc.bottom)
		if tc.bad {
			if err == nil {
				t.Errorf("divVolts(%v, %v, %v) = %v, want an error", tc.vin, tc.top, tc.bottom, got)
			}
			continue
		}
		if err != nil || math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("divVolts(%v, %v, %v) = %v (%v), want %v", tc.vin, tc.top, tc.bottom, got, err, tc.want)
		}
	}
	// 分压比照实写：下臂更大时那个数小于 1，对调过来就看不出这是升压侧了。
	for _, tc := range []struct {
		top, bottom float64
		want        string
	}{
		{30000, 10000, "1:3"},
		{10000, 10000, "1:1"},
		{15000, 10000, "1:1.5"},
		{4700, 10000, "1:0.47"},
		{1000, 0, "0"},
	} {
		if got := divRatioText(tc.top, tc.bottom); got != tc.want {
			t.Errorf("divRatioText(%v, %v) = %q, want %q", tc.top, tc.bottom, got, tc.want)
		}
	}
	// 漏掉的这一份电流是电池供电时唯一能看见它的地方，所以档位不能挑错。
	for _, tc := range []struct {
		vin, top, bottom float64
		want             string
	}{
		{10, 30000, 10000, "250 µA"},
		{10, 15000, 5000, "500 µA"},
		{12, 1e6, 1e6, "6 µA"},
		{24, 1000, 1000, "12 mA"},
		{12, 0, 1000, "0 A"},
	} {
		if got := siText(divBleeder(tc.vin, tc.top, tc.bottom), "A"); got != tc.want {
			t.Errorf("bleeder of %v on %v/%v = %q, want %q", tc.vin, tc.top, tc.bottom, got, tc.want)
		}
	}
}

// 换算成码那一步有两个决定要钉住：满量程除不过去时不许报一个 0 让人以为读到了零点，
// 以及撞顶以上的那个数要照实报出来——裁成 4095 就把「填错了」与「真撞顶」混成了一个数。
func TestDividerCode(t *testing.T) {
	for _, tc := range []struct {
		vout, scale float64
		bits        int
		want        int
	}{
		{2.5, 5, 12, 2048},
		{2.5, 5, 16, 32768},
		{6, 3.3, 12, 7445},
		{4, 5, 8, 204},
		{0, 5, 12, 0},
		{6, 0, 12, 0},
	} {
		if got := divCode(tc.vout, tc.scale, tc.bits); got != tc.want {
			t.Errorf("divCode(%v, %v, %d) = %d, want %d", tc.vout, tc.scale, tc.bits, got, tc.want)
		}
	}
	for _, tc := range []struct{ in, want int }{
		{0, 12}, {8, 8}, {10, 10}, {12, 12}, {16, 16}, {9, 12}, {24, 12}, {-1, 12},
	} {
		if got := divBitsClamp(tc.in); got != tc.want {
			t.Errorf("divBitsClamp(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

// 两句报错各指一处：Bad 让人改框里的字，Over 让人换电阻。顺序反了，一个打到一半的满量程
// 就会把人支去动那两颗好电阻。空草稿不是错——满量程那一格空着的本意就是「不换算成码」。
func TestDividerComplain(t *testing.T) {
	o := DividerToolOptions{Bad: "B", Over: "O"}
	for _, tc := range []struct {
		vin, top, bottom, scale string
		want                    string
	}{
		{"10", "30k", "10k", "5", ""},
		{"12", "10k", "10k", "3.3", "O"},
		{"12", "10k", "10k", "", ""},
		{"6", "10k", "10k", "3.3", ""},
		{"", "", "", "", ""},
		{"12", "10k", "", "3.3", ""},
		{"ab", "10k", "10k", "3.3", "B"},
		{"12", "10k", "10k", "ab", "B"},
		{"12", "0", "10k", "3.3", "B"},
		{"12", "10k", "10k", "0", "B"},
	} {
		if got := divComplain(tc.vin, tc.top, tc.bottom, tc.scale, o); got != tc.want {
			t.Errorf("divComplain(%q, %q, %q, %q) = %q, want %q", tc.vin, tc.top, tc.bottom, tc.scale, got, tc.want)
		}
	}
}

// 面板那一路要钉的是四件事：四行读数报的是同一次计算，换位宽只重算 ADC 码那一行，
// 满量程读不出时那一行整条撤掉，以及宿主在别处改数时读数跟上。
func TestDividerTool(t *testing.T) {
	vin, top, bottom, scale, bits := 10.0, 30000.0, 10000.0, 5.0, 12
	tt := ui.NewTester(func() {
		DividerTool("divider", &vin, &top, &bottom, &scale, &bits, DividerToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Output Copy")
	if got := tt.Clipboard(); got != "2.5 V" {
		t.Errorf("output = %q, want 10×10k/40k", got)
	}
	click(t, tt, "Ratio Copy")
	if got := tt.Clipboard(); got != "1:3" {
		t.Errorf("ratio = %q, want top over bottom", got)
	}
	click(t, tt, "Bleeder Copy")
	if got := tt.Clipboard(); got != "250 µA" {
		t.Errorf("bleeder = %q, want 10 V across 40 kΩ", got)
	}
	click(t, tt, "ADC code Copy")
	if got := tt.Clipboard(); got != "2048" {
		t.Errorf("code = %q, want half of a 12-bit scale", got)
	}
	// 换 16 位：只有 ADC 码那一行跟着动，分压本身与位宽无关。
	click(t, tt, "16")
	if bits != 16 {
		t.Errorf("host bits = %d, want it written back", bits)
	}
	click(t, tt, "ADC code Copy")
	if got := tt.Clipboard(); got != "32768" {
		t.Errorf("code = %q, want half of a 16-bit scale", got)
	}
	click(t, tt, "Output Copy")
	if got := tt.Clipboard(); got != "2.5 V" {
		t.Errorf("output = %q after switching bits, want it unchanged", got)
	}
	// 换上一臂：四行里三行跟着动，比例那行讲的是这两颗电阻本身。
	click(t, tt, "Top R1 (Ω)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("15k")
	tt.Frame()
	if top != 15000 {
		t.Errorf("host top = %v, want 15k read as a resistance", top)
	}
	click(t, tt, "Output Copy")
	if got := tt.Clipboard(); got != "4 V" {
		t.Errorf("output = %q, want 10×10k/25k", got)
	}
	click(t, tt, "Ratio Copy")
	if got := tt.Clipboard(); got != "1:1.5" {
		t.Errorf("ratio = %q, want 15k over 10k", got)
	}
	click(t, tt, "Bleeder Copy")
	if got := tt.Clipboard(); got != "400 µA" {
		t.Errorf("bleeder = %q, want 10 V across 25 kΩ", got)
	}
	// 满量程压到输出以下：说那句换电阻的，并且码照算不裁——撞顶与填错是两件事。
	click(t, tt, "Full scale (V)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("1")
	tt.Frame()
	find(t, tt, "output is above the ADC full scale")
	click(t, tt, "ADC code Copy")
	if got := tt.Clipboard(); got != "262140" {
		t.Errorf("code = %q, want the unclamped overflow, not 65535", got)
	}
	// 读不出数的草稿：报那句改字的，且不许动宿主。
	click(t, tt, "Full scale (V)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("ab")
	tt.Frame()
	find(t, tt, "not a number or resistance")
	if scale != 1 {
		t.Errorf("host scale = %v after a bad draft, want it left alone", scale)
	}
	// 宿主在别处把满量程撤成 0：那一行整条撤掉，而不是报一个 0（0 是「读到零点」）。
	scale = 0
	tt.Advance(100 * time.Millisecond)
	missing(t, tt, "ADC code Copy")
	// 宿主改输入：那一路没有 OnChange 经过，读数得由镜像那条 Watch 问出来。
	vin = 20
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Output Copy")
	if got := tt.Clipboard(); got != "8 V" {
		t.Errorf("output = %q after the host changed the input, want 20×10k/25k", got)
	}
	click(t, tt, "Bleeder Copy")
	if got := tt.Clipboard(); got != "800 µA" {
		t.Errorf("bleeder = %q, want 20 V across 25 kΩ", got)
	}
	// 读数不回写：这一件改值只有那四格输入与位宽。
	if vin != 20 || top != 15000 || bottom != 10000 || scale != 0 || bits != 16 {
		t.Errorf("host values = %v/%v/%v/%v/%v, want the readings not to write back",
			vin, top, bottom, scale, bits)
	}
}

// 一位一位敲一个数（每敲一个过一帧，那才是真人的节奏）：两格电阻要能写「10k」这种带字母的
// 串，所以打完之前不许被镜像那条 Watch 改写——敲 "4k7" 停在 4 或者窜成 47 都是打断打字。
func TestDividerToolTyping(t *testing.T) {
	vin, top, bottom, scale, bits := 10.0, 30000.0, 10000.0, 5.0, 12
	tt := ui.NewTester(func() {
		DividerTool("dividertype", &vin, &top, &bottom, &scale, &bits, DividerToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Bottom R2 (Ω)")
	tt.Key(ui.Cmd, ui.KeyA)
	for _, r := range "4k7" {
		tt.Type(string(r))
		tt.Frame()
	}
	if bottom != 4700 {
		t.Errorf("host bottom = %v, want 4k7 read as 4700", bottom)
	}
	// 10×4700/34700 = 1.3544…：分压那一路的读数按毫伏给，不写成 0.00135 V。
	click(t, tt, "Output Copy")
	if got := tt.Clipboard(); got != "1.35 V" {
		t.Errorf("output = %q, want 10 V across 30k/4k7", got)
	}
	click(t, tt, "Input (V)")
	tt.Key(ui.Cmd, ui.KeyA)
	for _, r := range "3.30" {
		tt.Type(string(r))
		tt.Frame()
	}
	if vin != 3.3 {
		t.Errorf("host input = %v, want 3.30 read as 3.3", vin)
	}
	click(t, tt, "Output Copy")
	if got := tt.Clipboard(); got != "446.97 mV" {
		t.Errorf("output = %q, want 3.3×4k7/34k7", got)
	}
	// 满量程那一格清空：不报红字，码那一行也跟着停（读不出正数就不换算）。
	click(t, tt, "Full scale (V)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type(" ")
	tt.Frame()
	missing(t, tt, "not a number or resistance")
	if scale != 5 {
		t.Errorf("host scale = %v after a blank draft, want it left alone", scale)
	}
}

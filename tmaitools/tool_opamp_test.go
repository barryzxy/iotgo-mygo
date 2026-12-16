package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 同相那一路必须带那个「1 +」：Rf = Rg 时是 2 倍而不是 1 倍，漏掉它的人会把跟随器算成
// 不存在。反相那一路的负号说的是相位，不能抹——抹了就没法解释示波器上那 180 度。
func TestOpAmpMath(t *testing.T) {
	for _, tc := range []struct {
		mode         int
		rg, rf, want float64
	}{
		{opaNonInv, 10000, 100000, 11}, {opaInv, 10000, 100000, -10},
		{opaNonInv, 10000, 10000, 2}, {opaInv, 4700, 4700, -1},
		{opaNonInv, 0, 100000, math.NaN()}, {opaInv, 10000, 0, math.NaN()},
		{opaNonInv, -1, 100000, math.NaN()},
	} {
		got := opaGain(tc.mode, tc.rg, tc.rf)
		if math.IsNaN(tc.want) != math.IsNaN(got) || (!math.IsNaN(tc.want) && math.Abs(got-tc.want) > 1e-9) {
			t.Errorf("opaGain(%v, %v, %v) = %v, want %v", tc.mode, tc.rg, tc.rf, got, tc.want)
		}
	}
	// dB 取绝对值：反相那一路在增益带宽表上那一栏从来不带符号，混进去会让人以为少了 6 dB。
	for _, tc := range []struct {
		gain, want float64
	}{{11, 20.83}, {-10, 20}, {1, 0}, {2, 6.02}, {0, math.NaN()}, {math.NaN(), math.NaN()}} {
		got := opaDb(tc.gain)
		if math.IsNaN(tc.want) != math.IsNaN(got) || (!math.IsNaN(tc.want) && math.Abs(got-tc.want) > 0.01) {
			t.Errorf("opaDb(%v) = %v, want %v", tc.gain, got, tc.want)
		}
	}
	// 那几串字各停在自己的单位上：倍数写「V/V」，抄进笔记第二天还知道它是电压比。
	for _, tc := range []struct {
		in   float64
		want string
	}{{11, "11 V/V"}, {-10, "-10 V/V"}, {2.28, "2.28 V/V"}} {
		if got := gainText(tc.in); got != tc.want {
			t.Errorf("gainText(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if got := gainText(math.NaN()); got != "—" {
		t.Errorf("gainText(NaN) = %q, want a dash", got)
	}
	// 断开反馈算出的 -inf dB 要写成破折号：那说的是没接，不是一个量出来的数。
	if got := dbText(math.Inf(-1)); got != "—" {
		t.Errorf("dbText(-inf) = %q, want a dash", got)
	}
	if got := dbText(20); got != "20 dB" {
		t.Errorf("dbText(20) = %q, want 20 dB", got)
	}
	// 0 V 输出要印成「0 V」而不是破折号——那是一颗真的没信号的运放。
	if got := outText(0); got != "0 V" {
		t.Errorf("outText(0) = %q, want a real zero", got)
	}
	if got := outText(-2.5); got != "-2.5 V" {
		t.Errorf("outText(-2.5) = %q, want the inversion kept", got)
	}
	// 那只电阻按模式改名，认不得的模式退回同相那一档：一排钮里总得有一颗亮着。
	o := OpAmpToolOptions{Ground: "G", Input: "I"}
	if got := opaWords(opaInv, o); got != "I" {
		t.Errorf("opaWords(inv) = %q, want the input-resistor name", got)
	}
	if got := opaWords(7, o); got != "G" {
		t.Errorf("opaWords(7) = %q, want the ground-resistor name", got)
	}
	if got := opaClamp(7); got != opaNonInv {
		t.Errorf("opaClamp(7) = %v, want non-inverting", got)
	}
}

// 两只电阻先问、输入格后问：那两格是这条式子的分母与分子，把「10x」也报成「读不出一个
// 数」会让人去改输入电压那一格，而该改的是阻值。空格不算错。
func TestOpAmpComplain(t *testing.T) {
	o := OpAmpToolOptions{BadOhm: "O", BadNum: "N"}
	for _, tc := range []struct {
		rg, rf, vin, want string
	}{
		{"10k", "100k", "0.25", ""},
		{"4k7", "10k", "-1", ""},
		{"10", "100", "1", ""},
		{"", "100k", "0.25", ""},
		{"10k", "", "0.25", ""},
		{"10k", "100k", "", ""},
		{"ab", "100k", "0.25", "O"},
		{"10k", "ab", "0.25", "O"},
		{"0", "100k", "0.25", "O"},
		{"10k", "100k", "ab", "N"},
		{"10k", "100k", "5°F", "N"},
	} {
		if got := opaComplain(tc.rg, tc.rf, tc.vin, o); got != tc.want {
			t.Errorf("opaComplain(%q, %q, %q) = %q, want %q", tc.rg, tc.rf, tc.vin, got, tc.want)
		}
	}
}

// 面板那一路要钉的是换接法会连着改三行读数与那一格的标题，以及同相那一档的输入阻抗必须
// 写成一句话而不是一个数——报「10 kΩ」会让人觉得换大 Rg 就能提高输入阻抗，那正是反相那一路的事。
func TestOpAmpTool(t *testing.T) {
	mode, rg, rf, vin := opaNonInv, 10000.0, 100000.0, 0.25
	tt := ui.NewTester(func() {
		OpAmpTool("opamp", &mode, &rg, &rf, &vin, OpAmpToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "Rg to ground (Ω)")
	missing(t, tt, "Rin from source (Ω)")
	click(t, tt, "Gain Copy")
	if got := tt.Clipboard(); got != "11 V/V" {
		t.Errorf("gain = %q, want 1 plus the ten-to-one ratio", got)
	}
	click(t, tt, "Gain (dB) Copy")
	if got := tt.Clipboard(); got != "20.83 dB" {
		t.Errorf("decibels = %q, want twenty point eight three", got)
	}
	click(t, tt, "Output Copy")
	if got := tt.Clipboard(); got != "2.75 V" {
		t.Errorf("output = %q, want eleven times the 0.25 V in", got)
	}
	click(t, tt, "Input impedance Copy")
	if got := tt.Clipboard(); got != "set by the op amp" {
		t.Errorf("impedance = %q, want the sentence rather than a fake number", got)
	}
	// 换到反相：同一个数换成 −10 倍，那一格的标题改名，输入阻抗则真的归它管了。
	click(t, tt, "Inverting")
	if mode != opaInv {
		t.Errorf("host mode = %v, want the picker to write back", mode)
	}
	find(t, tt, "Rin from source (Ω)")
	missing(t, tt, "Rg to ground (Ω)")
	click(t, tt, "Gain Copy")
	if got := tt.Clipboard(); got != "-10 V/V" {
		t.Errorf("gain = %q, want the inversion kept signed", got)
	}
	click(t, tt, "Input impedance Copy")
	if got := tt.Clipboard(); got != "10 kΩ" {
		t.Errorf("impedance = %q, want it read as the input resistor", got)
	}
	// 阻值那一格打到一半：报的是「读不出阻值」，宿主不动，那四行也不该被一串没敲完的字抹掉。
	click(t, tt, "Non-inverting")
	tt.Frame()
	click(t, tt, "Rf feedback (Ω)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("10x")
	tt.Frame()
	find(t, tt, "not a resistance (4.7k, 4k7, 10R)")
	if rf != 100000 {
		t.Errorf("host rf = %v after a bad draft, want it left alone", rf)
	}
	click(t, tt, "Gain Copy")
	if got := tt.Clipboard(); got != "11 V/V" {
		t.Errorf("gain = %q after a bad draft, want it left alone", got)
	}
	// 修成一个带字母的写法：宿主收的是 4700，增益跟着落到 1 + 4700/10000。
	// 再点一次那一格：刚按过复制钮，焦点不在输入框上。
	click(t, tt, "Rf feedback (Ω)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("4k7")
	tt.Frame()
	if rf != 4700 {
		t.Errorf("host rf = %v, want the letter-as-decimal form parsed", rf)
	}
	click(t, tt, "Gain Copy")
	if got := tt.Clipboard(); got != "1.47 V/V" {
		t.Errorf("gain = %q, want one plus the new ratio", got)
	}
	// 宿主在别处把那只到地的电阻换成 470：面板得跟上，且不能把「4k7」那串留在框里当规范形态。
	rg = 470
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Gain Copy")
	if got := tt.Clipboard(); got != "11 V/V" {
		t.Errorf("gain = %q, want the host's 470 used", got)
	}
	// 读数不回写：这一件改值只有那三格与那一排钮。
	if mode != opaNonInv || rg != 470 || rf != 4700 || vin != 0.25 {
		t.Errorf("host = %v/%v/%v/%v, want the readings not to write back", mode, rg, rf, vin)
	}
}

// 缺 label 或漏绑一个指针会让面板安静地什么都不算，所以在装配期就 panic。认不得的接法
// 退回同相那一档，并且把夹好的数写回宿主。
func TestOpAmpToolGuards(t *testing.T) {
	mode, rg, rf, vin := opaNonInv, 10000.0, 100000.0, 0.25
	panics(t, "OpAmpTool without a label", func() {
		render(func() { OpAmpTool("", &mode, &rg, &rf, &vin, OpAmpToolOptions{}) })
	})
	panics(t, "OpAmpTool without a bound pointer", func() {
		render(func() { OpAmpTool("opamp", &mode, &rg, nil, &vin, OpAmpToolOptions{}) })
	})
	mode = 5
	tt := ui.NewTester(func() {
		OpAmpTool("opamp", &mode, &rg, &rf, &vin, OpAmpToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)
	if mode != opaNonInv {
		t.Errorf("host mode = %v, want an unknown wiring clamped to non-inverting", mode)
	}
	click(t, tt, "Gain Copy")
	if got := tt.Clipboard(); got != "11 V/V" {
		t.Errorf("gain = %q, want the clamped wiring used", got)
	}
}

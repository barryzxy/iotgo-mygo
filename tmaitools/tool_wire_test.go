package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 回路是两根而不是一根：把「单程米数」直接进 R = ρL/A 会得到一半的压降，那正是
// 现场最常见的错。所以这一步得单独钉住。
func TestWireLoop(t *testing.T) {
	for _, tc := range []struct{ in, want float64 }{{10, 20}, {0.5, 1}, {0, 0}, {-4, 0}} {
		if got := wireLoop(tc.in); got != tc.want {
			t.Errorf("wireLoop(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
	// 1.5 平方走 10 米：来回 20 米铜，按 0.017241 算是 0.23 Ω——与线规表上 1.5 mm² 那行对得上。
	if got := wireOhms(10, 1.5); math.Abs(got-0.22988) > 1e-5 {
		t.Errorf("wireOhms(10, 1.5) = %v, want 0.23", got)
	}
	if got := wireOhms(10, 0); got != 0 {
		t.Errorf("wireOhms with no section = %v, want zero rather than infinity", got)
	}
}

// 压降乘的是电流，损耗乘的是电流的平方：十安培时那两者差十倍，把损耗写成 U·I
// 会让人以为换粗线省不下什么。
func TestWireMath(t *testing.T) {
	r := wireOhms(10, 1.5)
	if got := wireDrop(5, r); math.Abs(got-1.1494) > 1e-4 {
		t.Errorf("wireDrop = %v, want 1.15 V", got)
	}
	if got := wireLoss(5, r); math.Abs(got-5.747) > 1e-3 {
		t.Errorf("wireLoss = %v, want five times the drop", got)
	}
	if got := wireShare(wireDrop(5, r), 12); math.Abs(got-9.5783) > 1e-4 {
		t.Errorf("wireShare = %v, want under a tenth", got)
	}
	if got := wireShare(1, 0); got != 0 {
		t.Errorf("share of a zero supply = %v, want zero instead of infinity", got)
	}
	for _, amps := range []float64{0, -1} {
		if got := wireDrop(amps, r); got != 0 {
			t.Errorf("wireDrop(%v) = %v, want nothing out of a current that is not above zero", amps, got)
		}
	}
	// 截面翻倍、压降减半；米数翻倍、压降也翻倍——这两条是抄单的人唯一会去核的比值。
	half := wireDrop(5, wireOhms(10, 3))
	if math.Abs(half-wireDrop(5, r)/2) > 1e-9 {
		t.Errorf("doubling the section gives %v, want half of %v", half, wireDrop(5, r))
	}
	if got := wireDrop(5, wireOhms(20, 1.5)); math.Abs(got-2*wireDrop(5, r)) > 1e-9 {
		t.Errorf("doubling the run gives %v, want twice %v", got, wireDrop(5, r))
	}
}

// 四格读不出正数就那一句：这一件四格用的是同一种读法，报「不是阻值」反而把人往错的格支走。
func TestWireComplain(t *testing.T) {
	o := WireDropToolOptions{Bad: "B"}
	for _, tc := range []struct {
		amps, metres, area, supply, want string
	}{
		{"5", "10", "1.5", "12", ""},
		{"", "10", "1.5", "12", ""},
		{"5", "10", "1.5", "", ""},
		{"ab", "10", "1.5", "12", "B"},
		{"5", "0", "1.5", "12", "B"},
		{"5", "10", "-1", "12", "B"},
		{"5", "10", "1,5", "12", ""},
	} {
		if got := wireComplain(tc.amps, tc.metres, tc.area, tc.supply, o); got != tc.want {
			t.Errorf("wireComplain(%q, %q, %q, %q) = %q, want %q", tc.amps, tc.metres, tc.area, tc.supply, got, tc.want)
		}
	}
}

// 面板那一路要钉的是：改哪一格四行都跟着动，而读数一行都不回写宿主。
func TestWireTool(t *testing.T) {
	amps, metres, area, supply := 5.0, 10.0, 1.5, 12.0
	tt := ui.NewTester(func() {
		WireDropTool("wire", &amps, &metres, &area, &supply, WireDropToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Loop resistance Copy")
	if got := tt.Clipboard(); got != "229.88 mΩ" {
		t.Errorf("loop = %q, want twenty metres of 1.5 square mm", got)
	}
	click(t, tt, "Voltage drop Copy")
	if got := tt.Clipboard(); got != "1.15 V" {
		t.Errorf("drop = %q, want 5 A across that loop", got)
	}
	click(t, tt, "Share of supply Copy")
	if got := tt.Clipboard(); got != "9.58 %" {
		t.Errorf("share = %q, want the number a datasheet limit is compared against", got)
	}
	click(t, tt, "Power lost Copy")
	if got := tt.Clipboard(); got != "5.75 W" {
		t.Errorf("loss = %q, want I squared R rather than U I", got)
	}
	// 换到 2.5 平方：四行里三行变小，占比那行也跟着降——这正是要比的那一列。
	click(t, tt, "Cross section (mm²)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("2.5")
	tt.Frame()
	click(t, tt, "Voltage drop Copy")
	if got := tt.Clipboard(); got != "689.64 mV" {
		t.Errorf("drop = %q, want it down with the section", got)
	}
	click(t, tt, "Share of supply Copy")
	if got := tt.Clipboard(); got != "5.75 %" {
		t.Errorf("share = %q, want it down with the drop", got)
	}
	// 敲进去的是「5a」这种读不出的串：报那一句，且不许动宿主。
	click(t, tt, "Current (A)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("5a")
	tt.Frame()
	find(t, tt, "not a number above zero")
	if amps != 5 {
		t.Errorf("host current = %v after a bad draft, want it left alone", amps)
	}
	// 宿主自己把米数拉长一倍：压降与损耗一起跟上，占比那行也是（截面还是刚才那 2.5 平方）。
	metres = 20
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Voltage drop Copy")
	if got := tt.Clipboard(); got != "1.38 V" {
		t.Errorf("drop = %q, want twice the ten-metre one", got)
	}
	click(t, tt, "Power lost Copy")
	if got := tt.Clipboard(); got != "6.9 W" {
		t.Errorf("loss = %q, want it up with the run", got)
	}
	if amps != 5 || area != 2.5 || supply != 12 {
		t.Errorf("host values = %v/%v/%v, want the readings not to write back", amps, area, supply)
	}
	// 缺参就 panic：四格少绑一根指针，那一行就读不出完整的数（与各件同一条口径）。
	panics(t, "WireDropTool without a label", func() {
		render(func() { WireDropTool("", &amps, &metres, &area, &supply, WireDropToolOptions{}) })
	})
	panics(t, "WireDropTool without a bound pointer", func() {
		render(func() { WireDropTool("wire", &amps, nil, &area, &supply, WireDropToolOptions{}) })
	})
}

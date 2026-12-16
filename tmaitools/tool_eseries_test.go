package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 三行标准值要各自站得住：就近那颗是买得到的，左右两档是「差一点也算能用」的余地。
// 就近取错方向（或把标准值自己判成「不是标准值」）都会让人订错一盘料。
func TestESeriesRound(t *testing.T) {
	for _, tc := range []struct {
		v     float64
		below string
		above string
		dev   string
	}{
		{6650, "6.2 kΩ", "6.8 kΩ", "+2.3%"},
		{4700, "4.7 kΩ", "4.7 kΩ", "±0%"},
		{500, "470 Ω", "510 Ω", "+2.0%"},
		{100, "100 Ω", "100 Ω", "±0%"},
		{9.5, "9.1 Ω", "10 Ω", "-4.2%"},
		// 量级要跟着走：6.65 M 与 6.65 k 是同一步，只是差九个数量级。
		{6.65e6, "6.2 MΩ", "6.8 MΩ", "+2.3%"},
	} {
		lo, hi := esBelow(ledE24, tc.v), ledUp(ledE24, tc.v)
		if got := ohmText(lo); got != tc.below {
			t.Errorf("esBelow(E24, %v) = %q, want %q", tc.v, got, tc.below)
		}
		if got := ohmText(hi); got != tc.above {
			t.Errorf("ledUp(E24, %v) = %q, want %q", tc.v, got, tc.above)
		}
		if got := esDevText(tc.v, esNearest(ledE24, tc.v)); got != tc.dev {
			t.Errorf("deviation at %v = %q, want %q", tc.v, got, tc.dev)
		}
	}
	// 平手时取高的那一边：与 ledUp 同一条理由，电阻大一点只是让电流小一点。
	if got := esNearest(ledE24, 460); got != 470 {
		t.Errorf("esNearest(E24, 460) = %v, want 470", got)
	}
	// 0 与负数没有「左右那一档」：回 0 让调用方的 ui.Show 把它们挡在外面。
	if got := esBelow(ledE24, 0); got != 0 {
		t.Errorf("esBelow(E24, 0) = %v, want 0", got)
	}
	if got := esDevText(0, 100); got != "" {
		t.Errorf("esDevText(0, 100) = %q, want empty", got)
	}
}

// 档位是这一件唯一的开关：换档只该动那三行标准值，「要多少」仍是同一个数。
// E6 最粗，4.7 k 在它上面直接就是标准值，而 E24 上 4.7 k 也在——所以 4.7 在两档都报 ±0%。
func TestESeriesTool(t *testing.T) {
	val, ser := 6650.0, 24
	tt := ui.NewTester(func() {
		ESeriesTool("es", &val, &ser, ESeriesToolOptions{})
	}, 520, 560)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Standard Copy")
	if got := tt.Clipboard(); got != "6.8 kΩ" {
		t.Errorf("standard = %q, want the E24 pick", got)
	}
	click(t, tt, "One step below Copy")
	if got := tt.Clipboard(); got != "6.2 kΩ" {
		t.Errorf("below = %q, want 6.2 kΩ", got)
	}
	click(t, tt, "Deviation Copy")
	if got := tt.Clipboard(); got != "+2.3%" {
		t.Errorf("deviation = %q, want +2.3%%", got)
	}

	// 退到 E6：6.8 k 仍是标准值，但下邻变成 4.7 k——粗档的余地更大，这一行要说实话。
	click(t, tt, "E6")
	tt.Frame()
	click(t, tt, "Standard Copy")
	if got := tt.Clipboard(); got != "6.8 kΩ" {
		t.Errorf("E6 standard = %q, want 6.8 kΩ", got)
	}
	click(t, tt, "One step below Copy")
	if got := tt.Clipboard(); got != "4.7 kΩ" {
		t.Errorf("E6 below = %q, want 4.7 kΩ", got)
	}
	if val != 6650 {
		t.Errorf("host value = %v, want the need left alone", val)
	}

	// 字母写法照收：打「4k7」要落回 4700，且框里那串字被规范成读数用的同一个数。
	click(t, tt, "Needed")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("4k7")
	tt.Frame()
	if val != 4700 {
		t.Errorf("host value = %v, want 4700", val)
	}
	click(t, tt, "Standard Copy")
	if got := tt.Clipboard(); got != "4.7 kΩ" {
		t.Errorf("E6 standard = %q, want 4.7 kΩ", got)
	}
	click(t, tt, "Deviation Copy")
	if got := tt.Clipboard(); got != "±0%" {
		t.Errorf("deviation = %q, want ±0%% for a stock value", got)
	}

	// 读不出阻值：报一句并把三行标准值撤掉——那三行仍是上一颗的数，留着比撤掉更骗人。
	click(t, tt, "Needed")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("kk")
	tt.Frame()
	find(t, tt, "not a resistance (4.7k, 4k7, 10R)")
	missing(t, tt, "Standard Copy")

	// 宿主在别处改了数：读数跟上，档位仍是人挑的那一档。
	val = 1500
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Standard Copy")
	if got := tt.Clipboard(); got != "1.5 kΩ" {
		t.Errorf("host change = %q, want 1.5 kΩ", got)
	}
	if ser != 6 {
		t.Errorf("host series = %v, want the picker to stay on E6", ser)
	}
}

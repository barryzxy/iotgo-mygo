package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 那一格吃的是「数字加单位」，所以真正会坏的是后缀表：inch 排在 in 之后会把「0.1inch」
// 读成十分之一英寸，复数少剥一个字母会把「15mils」报成读不出——两种都错得像是算对了。
func TestBoardMil(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want float64
	}{
		{"15", 15}, {"15mil", 15}, {"15 mil", 15}, {"15mils", 15}, {"15thou", 15},
		{"0.38mm", 0.38 / 0.0254}, {"0,38 mm", 0.38 / 0.0254},
		{"35um", 35 / 25.4}, {"35µm", 35 / 25.4},
		{"1oz", 1.37}, {"0.005in", 5}, {"0.005inch", 5}, {"0.005inches", 5},
	} {
		got, err := boardMil(tc.in)
		if err != nil {
			t.Errorf("boardMil(%q): %v", tc.in, err)
			continue
		}
		if math.Abs(got-tc.want) > 1e-9*math.Abs(tc.want) {
			t.Errorf("boardMil(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	for _, bad := range []string{"", "  ", "abc", "0", "-1mil", "15x", "mil", "0.38xm", "nan"} {
		if _, err := boardMil(bad); err == nil {
			t.Errorf("boardMil(%q) read a number, want it refused", bad)
		}
	}
}

// 读数那几种写法各管一头：大于等于一的按三位小数削零（381 µm 不该写成「381.00」，
// 那像是量出来的），更小的走四位有效数字（0.0149606 in 收口成「0.02」等于没报）。
func TestBoardText(t *testing.T) {
	for _, tc := range []struct {
		in   float64
		want string
	}{
		{15, "15"}, {500, "500"}, {1000, "1000"}, {14.960629921259843, "14.961"},
		{1.37, "1.37"}, {0.38, "0.38"}, {0.014960629921259843, "0.01496"},
		{0.00274, "0.00274"}, {0.069596, "0.0696"},
	} {
		if got := boardText(tc.in); got != tc.want {
			t.Errorf("boardText(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// 报错只有那一句：空草稿不算错（那是还没打字），认得出长度才算过。
func TestBoardComplain(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"15", ""}, {"0.38mm", ""}, {"2oz", ""}, {"", ""}, {"  ", ""},
		{"abc", "B"}, {"0", "B"}, {"-3mil", "B"}, {"15x", "B"},
	} {
		if got := boardComplain(tc.in, "B"); got != tc.want {
			t.Errorf("boardComplain(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// 面板要钉的是这一件存在的理由：打进去哪一种单位，那一行就得原样回得来——
// 0.38 mm 绕一圈变成「0.3800001」或干脆回「14.961」，人都得再按一次计算器。
func TestBoardUnitsTool(t *testing.T) {
	text := "0.38mm"
	tt := ui.NewTester(func() {
		BoardUnitsTool("units", &text, BoardUnitsToolOptions{})
	}, 520, 600)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "In mil Copy")
	if got := tt.Clipboard(); got != "14.961" {
		t.Errorf("mil = %q, want the 0.38 mm row of the IPC table", got)
	}
	click(t, tt, "In millimetres Copy")
	if got := tt.Clipboard(); got != "0.38" {
		t.Errorf("millimetres = %q, want the figure back", got)
	}
	click(t, tt, "In micrometres Copy")
	if got := tt.Clipboard(); got != "380" {
		t.Errorf("micrometres = %q, want 380", got)
	}
	click(t, tt, "In inches Copy")
	if got := tt.Clipboard(); got != "0.01496" {
		t.Errorf("inches = %q, want four significant digits", got)
	}
	click(t, tt, "In copper ounces Copy")
	if got := tt.Clipboard(); got != "10.92" {
		t.Errorf("ounces = %q, want 10.92", got)
	}
	// 框里那串字是人从制板厂邮件里抄的，五个读数一个字都不许改写它。
	if text != "0.38mm" {
		t.Errorf("host text = %q, want the draft left alone", text)
	}

	// 换成铜厚那一头：2 oz 就是 35 µm 那层的两倍厚，英寸行要跟着翻上去。
	text = "2oz"
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "In mil Copy")
	if got := tt.Clipboard(); got != "2.74" {
		t.Errorf("two ounce = %q mil, want the datasheet's 2.74", got)
	}
	click(t, tt, "In copper ounces Copy")
	if got := tt.Clipboard(); got != "2" {
		t.Errorf("ounces = %q, want 2 back", got)
	}
	click(t, tt, "In inches Copy")
	if got := tt.Clipboard(); got != "0.00274" {
		t.Errorf("inches = %q, want the ounce folded back", got)
	}

	// 35 µm 与 1 oz 是同一层铜的两个名字：这两行读到一处，表就没写歪。
	text = "35um"
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "In copper ounces Copy")
	if got := tt.Clipboard(); got != "1.006" {
		t.Errorf("ounces from 35 um = %q, want the hair over one", got)
	}

	// 敲一串读不出的字：报那一句，五行一起撤——留半排上一颗的数比不排更像真数。
	click(t, tt, "Length (mil, mm, µm, in or oz)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("abc")
	tt.Frame()
	find(t, tt, "not a length (15mil, 0.38mm, 2oz)")
	missing(t, tt, "In mil Copy")
	missing(t, tt, "In copper ounces Copy")

	// 清空是「还没开始」，不是错：那一句不该冒出来，但读数同样不画。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type(" ")
	tt.Frame()
	missing(t, tt, "not a length (15mil, 0.38mm, 2oz)")
	missing(t, tt, "In mil Copy")
	if text != " " {
		t.Errorf("host text = %q, want the cleared draft kept", text)
	}
}

// Hint 是「oz 是 35 µm 一层铜」那句交代：给才画，没给就一行空地留在读数上面。
func TestBoardUnitsToolHint(t *testing.T) {
	text := "15"
	tt := ui.NewTester(func() {
		BoardUnitsTool("units", &text, BoardUnitsToolOptions{Hint: "ONE OZ IS 35 UM"})
	}, 520, 600)
	tt.Advance(300 * time.Millisecond)
	find(t, tt, "ONE OZ IS 35 UM")

	tt2 := ui.NewTester(func() {
		BoardUnitsTool("units", &text, BoardUnitsToolOptions{})
	}, 520, 600)
	tt2.Advance(300 * time.Millisecond)
	missing(t, tt2, "ONE OZ IS 35 UM")

	panics(t, "BoardUnitsTool without a label", func() {
		render(func() { BoardUnitsTool("", &text, BoardUnitsToolOptions{}) })
	})
	panics(t, "BoardUnitsTool without a bound pointer", func() {
		render(func() { BoardUnitsTool("units", nil, BoardUnitsToolOptions{}) })
	})
}

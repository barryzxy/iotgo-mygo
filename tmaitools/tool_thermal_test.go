package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 温度那一格必须认负数与 0：冷库、室外机箱、冬天上车的那一颗，环境就是零下，
// 把它读成「没填」会让人以为超限是那三格正数算出来的。datasheet 上复制下来常粘着
// 「°C」「C」与排印用的长负号，那三段是装饰，不是打错了的数。
func TestParseCelsius(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want float64
	}{
		{"25", 25}, {"-40", -40}, {"−25 °C", -25}, {"0", 0}, {"1,5", 1.5},
		{"85C", 85}, {" 25 ", 25}, {"+10", 10}, {"-0.5", -0.5},
	} {
		if got, err := parseCelsius(tc.in); err != nil || got != tc.want {
			t.Errorf("parseCelsius(%q) = %v, %v, want %v", tc.in, got, err, tc.want)
		}
	}
	for _, bad := range []string{"", "ab", "°", "50°F", "NaN", "Inf", "--5"} {
		if got, err := parseCelsius(bad); err == nil {
			t.Errorf("parseCelsius(%q) = %v, want an error", bad, got)
		}
	}
}

// 结温与余量这两式最容易错的是「算不出来时给什么」：0 是一个完全可能的结温（零下 40 °C
// 的环境配上一点功耗），拿它当没有答案，面板就会摆出一行「0 °C」说这颗芯片冰着。
func TestThermalMath(t *testing.T) {
	for _, tc := range []struct {
		watts, theta, ambient, want float64
	}{
		{0.5, 62.5, 25, 56.25},
		{0.5, 62.5, -40, -8.75},
		{1, 62.5, 25, 87.5},
		{0, 62.5, 25, math.NaN()},
		{-1, 62.5, 25, math.NaN()},
		{0.5, 0, 25, math.NaN()},
	} {
		got := thJunction(tc.watts, tc.theta, tc.ambient)
		if math.IsNaN(tc.want) != math.IsNaN(got) || (!math.IsNaN(tc.want) && math.Abs(got-tc.want) > 1e-9) {
			t.Errorf("thJunction(%v, %v, %v) = %v, want %v", tc.watts, tc.theta, tc.ambient, got, tc.want)
		}
	}
	for _, tc := range []struct {
		limit, junction, want float64
	}{
		{125, 56.25, 68.75},
		{100, 108, -8},
		{80, 85, -5},
		{0, 56.25, math.NaN()},
		{125, math.NaN(), math.NaN()},
	} {
		got := thLeft(tc.limit, tc.junction)
		if math.IsNaN(tc.want) != math.IsNaN(got) || (!math.IsNaN(tc.want) && math.Abs(got-tc.want) > 1e-9) {
			t.Errorf("thLeft(%v, %v) = %v, want %v", tc.limit, tc.junction, got, tc.want)
		}
	}
	// 那几串字要停在「度」这一档上：半度的余量被量级表印成「500 m°C」是笑话，
	// 而已经超了的那一截必须带着负号出来，红字不能替人记下差几度。
	for _, tc := range []struct {
		in   float64
		want string
	}{{56.25, "56.25 °C"}, {-8, "-8 °C"}, {0, "0 °C"}, {0.5, "0.5 °C"}, {85, "85 °C"}} {
		if got := degText(tc.in); got != tc.want {
			t.Errorf("degText(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if got := degText(math.NaN()); got != "—" {
		t.Errorf("degText(NaN) = %q, want a dash", got)
	}
}

// 四格先问读不读得出数，再问结温越没越过上限：那一格才打到一半时结温可能读成一个偏大的数，
// 这时候说「顶到上限」是把人往电路那边支走，而该说的只有「这格读不出一个数」。
func TestThermalComplain(t *testing.T) {
	o := JunctionToolOptions{Bad: "B", Over: "O"}
	for _, tc := range []struct {
		watts, theta, ambient, limit, want string
	}{
		{"0.5", "62.5", "25", "125", ""},
		{"0.5", "62.5", "-40", "125", ""},
		{"2", "62.5", "25", "125", "O"},
		{"2", "62.5", "-40", "125", ""},
		{"2", "62.5", "-40", "80", "O"},
		{"", "62.5", "25", "125", ""},
		{"0.5", "", "25", "125", ""},
		{"0.5", "62.5", "", "125", ""},
		{"0.5", "62.5", "25", "", ""},
		{"ab", "62.5", "25", "125", "B"},
		{"0.5", "0", "25", "125", "B"},
		{"0.5", "62.5", "50°F", "125", "B"},
		{"2", "62.5", "25", "1x", "B"},
	} {
		if got := thComplain(tc.watts, tc.theta, tc.ambient, tc.limit, o); got != tc.want {
			t.Errorf("thComplain(%q, %q, %q, %q) = %q, want %q",
				tc.watts, tc.theta, tc.ambient, tc.limit, got, tc.want)
		}
	}
}

// 面板那一路要钉的是余量会走成负数、坏草稿不许把已有的读数撤干净，以及算不出来时两行一起撤——
// 留一行「0 °C」看着像一颗很凉的芯片，而实情是有一格还没填上。
func TestJunctionTool(t *testing.T) {
	watts, theta, ambient, limit := 0.5, 62.5, 25.0, 125.0
	tt := ui.NewTester(func() {
		JunctionTool("th", &watts, &theta, &ambient, &limit, JunctionToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Junction (°C) Copy")
	if got := tt.Clipboard(); got != "56.25 °C" {
		t.Errorf("junction = %q, want 25 °C plus 31.25 °C of rise", got)
	}
	click(t, tt, "Headroom Copy")
	if got := tt.Clipboard(); got != "68.75 °C" {
		t.Errorf("headroom = %q, want it short of the 125 °C limit", got)
	}
	// 环境换到零下 40 °C：结温跟着落到零下，余量则涨到 133.75 度——那一行是「还差几度」，
	// 不是「还有多少度可以烧」。
	click(t, tt, "Ambient (°C)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("-40")
	tt.Frame()
	if ambient != -40 {
		t.Errorf("host ambient = %v, want the draft written back", ambient)
	}
	click(t, tt, "Junction (°C) Copy")
	if got := tt.Clipboard(); got != "-8.75 °C" {
		t.Errorf("junction = %q, want it measured from minus forty", got)
	}
	click(t, tt, "Headroom Copy")
	if got := tt.Clipboard(); got != "133.75 °C" {
		t.Errorf("headroom = %q, want it widened by the colder ambient", got)
	}
	// 功耗抬到两瓦：结温 85 °C，对 125 °C 的上限还剩 40 度，那一句超限不许出现。
	click(t, tt, "Power dissipated")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("2")
	tt.Frame()
	click(t, tt, "Junction (°C) Copy")
	if got := tt.Clipboard(); got != "85 °C" {
		t.Errorf("junction = %q, want -40 plus two hundred and fifty", got)
	}
	missing(t, tt, "junction is past the limit")
	// 把上限收成 80：余量翻成负五度，那一句超限同时出来。抄单子的人要正好看清差几度。
	click(t, tt, "Limit (°C)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("80")
	tt.Frame()
	find(t, tt, "junction is past the limit")
	click(t, tt, "Headroom Copy")
	if got := tt.Clipboard(); got != "-5 °C" {
		t.Errorf("headroom = %q, want the overshoot kept signed", got)
	}
	// 温度那一格打到一半：报的是「读不出一个数」，宿主不动，那两行也留着——
	// 它们是三个既成事实的推论，不该被一串没敲完的字抹掉。
	click(t, tt, "Ambient (°C)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("50°F")
	tt.Frame()
	find(t, tt, "not a number above zero")
	if ambient != -40 {
		t.Errorf("host ambient = %v after a bad draft, want it left alone", ambient)
	}
	click(t, tt, "Junction (°C) Copy")
	if got := tt.Clipboard(); got != "85 °C" {
		t.Errorf("junction = %q after a bad draft, want it left alone", got)
	}
	// 宿主把热阻改成 0（那说的是没填 θJA）：两行一起撤掉，而不是印一个「-40 °C」。
	theta = 0
	tt.Advance(100 * time.Millisecond)
	missing(t, tt, "Junction (°C) Copy")
	missing(t, tt, "Headroom Copy")
	// 补回一个真热阻，两行回来，且用的是宿主改过的瓦数。
	theta = 62.5
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Junction (°C) Copy")
	if got := tt.Clipboard(); got != "85 °C" {
		t.Errorf("junction = %q, want the rows back", got)
	}
	// 读数不回写：这一件改值只有那四格。
	if watts != 2 || theta != 62.5 || ambient != -40 || limit != 80 {
		t.Errorf("host values = %v/%v/%v/%v, want the readings not to write back",
			watts, theta, ambient, limit)
	}
}

package components

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

// slider_test.go 验的是外壳那几件原生管不着的事：区间收成什么、读数怎么写、
// 读数会不会跟着绑定值变、step 有没有真的交给原生吸附。轨道好不好看交给眼睛。

// 两端都没填时用 0~100；上端不大于下端时抬到下端 +1，而不是原样交给原生除零。
func TestSliderBoundsDefaultsAndRepairs(t *testing.T) {
	for _, tc := range []struct{ min, max, lo, hi float64 }{
		{0, 0, 0, 100},
		{0, 1, 0, 1},
		{-10, 10, -10, 10},
		{5, 5, 5, 6},
		{100, 20, 100, 101},
		{-5, -5, -5, -4},
	} {
		if lo, hi := SliderBounds(tc.min, tc.max); lo != tc.lo || hi != tc.hi {
			t.Fatalf("SliderBounds(%v, %v) = %v~%v, 应为 %v~%v", tc.min, tc.max, lo, hi, tc.lo, tc.hi)
		}
	}
}

// 小数位按步长数出来：0.5 一位、0.05 两位、整步长不补零。数错一位，读数就写着
// 「1.5 秒」而实际只能拖到 1 或 2。
func TestNumberDecimalsFromStep(t *testing.T) {
	for _, tc := range []struct {
		step float64
		want int
	}{
		{1, 0}, {5, 0}, {0.1, 1}, {0.5, 1}, {0.05, 2}, {0.25, 2}, {0.001, 3},
		{0, 0}, {-1, 0}, {math.NaN(), 0}, {math.Inf(1), 0},
	} {
		if got := numberDecimals(tc.step); got != tc.want {
			t.Fatalf("numberDecimals(%v) = %d, 应为 %d", tc.step, got, tc.want)
		}
	}
}

// 读数默认按步长写；宿主给了 Format 就完全听宿主的。
func TestSliderFormatterFollowsStepOrHost(t *testing.T) {
	if got := sliderFormatter(nil, 1)(42); got != "42" {
		t.Fatalf("整步长写成 %q，不该补小数", got)
	}
	if got := sliderFormatter(nil, 0.05)(0.1); got != "0.10" {
		t.Fatalf("步长 0.05 写成 %q，应为 0.10", got)
	}
	// 连续滑块（无步长）留两位上限，但不写 42.00 这种假精度。
	if got := sliderFormatter(nil, 0)(42); got != "42" {
		t.Fatalf("连续滑块的读数写成 %q", got)
	}
	if got := sliderFormatter(nil, 0)(33.333); got != "33.33" {
		t.Fatalf("连续滑块的读数写成 %q，应为 33.33", got)
	}
	host := sliderFormatter(func(v float64) string { return "自定义" }, 1)
	if got := host(7); got != "自定义" {
		t.Fatalf("Format 被忽略了，拿到 %q", got)
	}
}

// 填了 ShowValue 后，读数与旋钮必须绑在同一个值上：拖一下、按个箭头、或者宿主
// 从程序里改 *value，那段字都得跟着变。读的是另一份拷贝时界面就会「数字不动、
// 旋钮在动」。
func TestSliderReadoutFollowsTheBinding(t *testing.T) {
	value := 30.0
	tt := newTester(t, column(func(c *ui.Context) {
		Slider(c.Key("interval"), &value, SliderProps{Label: "上报间隔", Step: 1, ShowValue: true})
	}))
	if !tt.HasText("30") {
		t.Fatal("初始读数没画出来")
	}
	value = 75
	settle(tt)
	if !tt.HasText("75") {
		t.Fatalf("从外部改绑定值后读数没跟上，屏幕上的文字是 %v", tt.Texts())
	}
	// 换一条路：从键盘改。Tab 把焦点送进滑块，右箭头按 step 加一。
	tt.Key(0, ui.KeyTab)
	settle(tt)
	tt.Key(0, ui.KeyRight)
	settle(tt)
	if !tt.HasText("76") {
		t.Fatalf("按一次右箭头后读数停在 %v，说明它和旋钮不是同一个值", tt.Texts())
	}
}

// 没填 ShowValue 就不该有多余的数字占那一行。
func TestSliderKeepsQuietWithoutShowValue(t *testing.T) {
	value := 30.0
	tt := newTester(t, column(func(c *ui.Context) {
		Slider(c.Key("level"), &value, SliderProps{Label: "亮度"})
	}))
	if tt.HasText("30") {
		t.Fatal("没开 ShowValue 却画了读数")
	}
}

// 原生滑块自己不带名字，Label 得一路传到无障碍树，否则读屏只念「滑块」。
func TestSliderLabelNamesTheControl(t *testing.T) {
	value := 10.0
	tt := newTester(t, column(func(c *ui.Context) {
		Slider(c.Key("gain"), &value, SliderProps{Label: "采样倍率"})
	}))
	if _, ok := tt.AccessByRole(ui.RoleSlider, "采样倍率"); !ok {
		t.Fatal("滑块没有以字段名进入无障碍树")
	}
}

// Step 必须交给原生，否则拖动不吸附：这里按下右箭头，看它是不是跳了一整个
// 步长而不是百分之一区间。
func TestSliderStepSnapsKeyboardMoves(t *testing.T) {
	value := 0.0
	tt := newTester(t, column(func(c *ui.Context) {
		Slider(c.Key("rate"), &value, SliderProps{Label: "波特率档位", Min: 0, Max: 100, Step: 25})
	}))
	tt.Key(0, ui.KeyTab)
	settle(tt)
	tt.Key(0, ui.KeyRight)
	settle(tt)
	if value != 25 {
		t.Fatalf("按一次右箭头把 0 变成了 %v，步长没有交给原生", value)
	}
}

// 区间滑块有两个旋钮，读数写「下 – 上」，两端都要跟着绑定走。
func TestRangeSliderReadoutShowsBothEnds(t *testing.T) {
	low, high := 20.0, 80.0
	tt := newTester(t, column(func(c *ui.Context) {
		RangeSlider(c.Key("window"), &low, &high, SliderProps{Label: "时间窗", Step: 1, ShowValue: true})
	}))
	if !tt.HasText("20 – 80") {
		t.Fatalf("没画出区间读数，屏幕上的文字是 %v", tt.Texts())
	}
	high = 95
	settle(tt)
	if !tt.HasText("20 – 95") {
		t.Fatalf("改了上界之后读数没跟上，屏幕上的文字是 %v", tt.Texts())
	}
}

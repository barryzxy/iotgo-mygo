package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 加权那一条最容易被写成 (active+sleep)/2：那是把一半时间当成活动，而占比是人填的。
// 占比满 100 时休眠电流不该再掺进来，归零时则整块由它说话——两头都得对上。
func TestBatteryMath(t *testing.T) {
	for _, tc := range []struct {
		active, duty, sleep, want float64
	}{
		{80, 25, 2, 21.5}, {80, 100, 2, 80}, {80, 0, 2, 2}, {50, 50, 10, 30},
		{0, 25, 2, math.NaN()}, {80, -1, 2, math.NaN()}, {80, 101, 2, math.NaN()},
		{80, 25, 0, math.NaN()}, {math.NaN(), 25, 2, math.NaN()},
	} {
		got := batAvg(tc.active, tc.duty, tc.sleep)
		if math.IsNaN(tc.want) != math.IsNaN(got) || (!math.IsNaN(tc.want) && math.Abs(got-tc.want) > 1e-9) {
			t.Errorf("batAvg(%v, %v, %v) = %v, want %v", tc.active, tc.duty, tc.sleep, got, tc.want)
		}
	}
	// 效率要收在 (0, 100]：100 % 是「DC-DC 与自放电我另算」，一条合法的问法；
	// 超过 100 % 说的是取出比存下的还多，那印在面板上和一个真数一模一样。
	for _, tc := range []struct {
		capacity, eff, avg, want float64
	}{
		{2000, 90, 21.5, 83.72093}, {2000, 100, 100, 20}, {2000, 90, 2, 900},
		{2000, 0, 10, math.NaN()}, {2000, 150, 10, math.NaN()},
		{0, 90, 10, math.NaN()}, {2000, 90, 0, math.NaN()}, {2000, 90, -1, math.NaN()},
	} {
		got := batHours(tc.capacity, tc.eff, tc.avg)
		want := tc.want
		if math.IsNaN(want) != math.IsNaN(got) || (!math.IsNaN(want) && math.Abs(got-want) > 1e-4) {
			t.Errorf("batHours(%v, %v, %v) = %v, want %v", tc.capacity, tc.eff, tc.avg, got, want)
		}
	}
}

// 四个单位是一级一级补上去的：够一天才写天，够一月才写月。把 2 小时也写成
// 「2 h · 0.08 d · 0.003 mo」会把唯一的宽读数变成噪声，而月/年那两档靠 30.44 与
// 365.24 折算——按 30 天当月会把一年数成十三个月。
func TestBatterySpan(t *testing.T) {
	o := BatteryToolOptions{Hour: "h", Day: "d", Month: "mo", Year: "y"}
	for _, tc := range []struct {
		hours float64
		want  string
	}{
		{2, "2 h"}, {24, "24 h · 1 d"}, {83.72093, "83.72 h · 3.49 d"},
		{800, "800 h · 33.33 d · 1.1 mo"},
		{9600, "9600 h · 400 d · 13.14 mo · 1.1 y"},
		{0, "—"}, {-5, "—"}, {math.NaN(), "—"},
	} {
		if got := batSpan(tc.hours, o); got != tc.want {
			t.Errorf("batSpan(%v) = %q, want %q", tc.hours, got, tc.want)
		}
	}
	// 单位词全从说法位来：中文宿主写「小时」，就不该在同一行里混进一个 mo。
	zh := BatteryToolOptions{Hour: "小时", Day: "天", Month: "个月", Year: "年"}
	if got := batSpan(48, zh); got != "48 小时 · 2 天" {
		t.Errorf("batSpan(48) = %q, want the host's unit words", got)
	}
}

// 五格先问读不读得出数，再问两个百分数落没落在说得出话的区间里。顺序不能反——「8,5」
// 那串才打一半时读不出数，这时候说百分数不对是把人往错的格子上支走。空格不算错。
func TestBatteryComplain(t *testing.T) {
	o := BatteryToolOptions{Bad: "B", Pct: "P"}
	for _, tc := range []struct {
		cap, active, duty, sleep, eff, want string
	}{
		{"2000", "80", "25", "2", "90", ""},
		{"2000", "80", "0", "2", "100", ""},
		{"2000", "80", "150", "2", "90", "P"},
		{"2000", "80", "25", "2", "150", "P"},
		{"2000", "80", "25", "2", "0", "P"},
		{"2000", "80", "-5", "2", "90", "B"},
		{"2000", "ab", "25", "2", "90", "B"},
		{"0", "80", "25", "2", "90", "B"},
		{"2000", "0", "25", "2", "90", "B"},
		{"2000", "80", "25", "0", "90", "B"},
		{"", "80", "25", "2", "90", ""},
		{"2000", "80", "", "2", "90", ""},
		{"2000", "80", "25", "2", "", ""},
	} {
		if got := batComplain(tc.cap, tc.active, tc.duty, tc.sleep, tc.eff, o); got != tc.want {
			t.Errorf("batComplain(%q, %q, %q, %q, %q) = %q, want %q",
				tc.cap, tc.active, tc.duty, tc.sleep, tc.eff, got, tc.want)
		}
	}
}

// 面板那一路要钉的是三行读数连着同一根平均电流、占比满 100 时第三行必须消失，
// 以及坏草稿不许把已有的续航抹掉——挑电池的人正看着那一行。
func TestBatteryTool(t *testing.T) {
	capacity, active, duty, sleep, eff := 2000.0, 80.0, 25.0, 2.0, 90.0
	tt := ui.NewTester(func() {
		BatteryTool("battery", &capacity, &active, &duty, &sleep, &eff, BatteryToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Average current Copy")
	if got := tt.Clipboard(); got != "21.5 mA" {
		t.Errorf("average = %q, want a quarter of eighty plus the rest asleep", got)
	}
	click(t, tt, "Runtime Copy")
	if got := tt.Clipboard(); got != "83.72 h · 3.49 d" {
		t.Errorf("runtime = %q, want hours then days only", got)
	}
	click(t, tt, "Sleep only Copy")
	if got := tt.Clipboard(); got != "900 h · 37.5 d · 1.23 mo" {
		t.Errorf("standby = %q, want the month tier reached", got)
	}
	// 占比敲满：平均电流就是活动电流，而纯休眠那一行与续航是同一个数，重复一遍只会
	// 让人以为是两个数，所以它必须消失。
	click(t, tt, "Active share (%)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("100")
	tt.Frame()
	if duty != 100 {
		t.Errorf("host duty = %v, want the draft written back", duty)
	}
	click(t, tt, "Average current Copy")
	if got := tt.Clipboard(); got != "80 mA" {
		t.Errorf("average = %q at full duty, want the active current alone", got)
	}
	click(t, tt, "Runtime Copy")
	if got := tt.Clipboard(); got != "22.5 h" {
		t.Errorf("runtime = %q, want four tenths of a day not reaching the day tier", got)
	}
	missing(t, tt, "Sleep only Copy")
	// 效率敲成 150：那一格读得出数，所以宿主照收，越界由这一件说而不替人改字；
	// 但三行一起撤——「150 %」算出的续航印出来和一个真数一模一样。
	click(t, tt, "Efficiency (%)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("150")
	tt.Frame()
	find(t, tt, "not a percentage from 0 to 100")
	if eff != 150 {
		t.Errorf("host efficiency = %v, want the readable draft kept", eff)
	}
	missing(t, tt, "Runtime Copy")
	missing(t, tt, "Average current Copy")
	// 修回九成，再把休眠电流打到一半：读不出数是改字，宿主那格不该跟着变。
	eff = 90
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Sleep current (mA)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("2x")
	tt.Frame()
	find(t, tt, "not a number above zero")
	if sleep != 2 {
		t.Errorf("host sleep = %v after a bad draft, want it left alone", sleep)
	}
	click(t, tt, "Runtime Copy")
	if got := tt.Clipboard(); got != "22.5 h" {
		t.Errorf("runtime = %q after a bad draft, want it left alone", got)
	}
	// 宿主在别处把活动电流改成 40：面板跟上，且不能把「2x」那串留在框里冒充规范形态。
	active = 40
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Average current Copy")
	if got := tt.Clipboard(); got != "40 mA" {
		t.Errorf("average = %q, want the host's forty milliamps used", got)
	}
	// 读数不回写：这一件改值只有那五格输入。
	if capacity != 2000 || active != 40 || duty != 100 || sleep != 2 || eff != 90 {
		t.Errorf("host = %v/%v/%v/%v/%v, want the readings not to write back",
			capacity, active, duty, sleep, eff)
	}
}

// 缺 label 或漏绑一个指针会让面板安静地什么都不算，所以在装配期就 panic。
func TestBatteryToolGuards(t *testing.T) {
	capacity, active, duty, sleep, eff := 2000.0, 80.0, 25.0, 2.0, 90.0
	panics(t, "BatteryTool without a label", func() {
		render(func() {
			BatteryTool("", &capacity, &active, &duty, &sleep, &eff, BatteryToolOptions{})
		})
	})
	panics(t, "BatteryTool without a bound pointer", func() {
		render(func() {
			BatteryTool("battery", &capacity, &active, &duty, nil, &eff, BatteryToolOptions{})
		})
	})
	// 宿主带着一个说得出话的数开机：三行读数与那五格标题都得在。
	tt := ui.NewTester(func() {
		BatteryTool("battery", &capacity, &active, &duty, &sleep, &eff, BatteryToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)
	find(t, tt, "Average current Copy")
	find(t, tt, "Sleep only Copy")
}

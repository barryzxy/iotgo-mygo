package health

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestActivityRingsLegend(t *testing.T) {
	rings := [3]Ring{{Label: "Move", Value: 1300, Goal: 600, Unit: "kcal"}, {Label: "Exercise", Value: 38, Goal: 30, Unit: "min"},
		{Label: "Stand", Value: 9, Goal: 12, Unit: "h"}}
	tt := ui.NewTester(padded(func() { ActivityRings(rings, ActivityRingsOptions{}) }), 420, 300)
	settles(t, tt)
	if !exact(tt, "1,300 / 600 kcal") || !exact(tt, "9 / 12 h") {
		t.Errorf("legend: %q", tt.Texts())
	}
	panics(t, "goal of 1", func() {
		ActivityRings([3]Ring{{Label: "a"}, {Label: "b", Goal: 1}, {Label: "c", Goal: 1}}, ActivityRingsOptions{})
	})
	panics(t, "repeated", func() {
		ActivityRings([3]Ring{{Label: "a", Goal: 1}, {Label: "a", Goal: 1}, {Label: "c", Goal: 1}}, ActivityRingsOptions{})
	})
}

func TestStepsGoal(t *testing.T) {
	// 步数是设备随时推进的活读数，得挂在信号上传进去：1.0 的视图只装配一轮，改普通
	// 变量到不了卡片，达标那一刻也就没有东西可换。
	steps := ui.NewSignal(7840)
	tt := ui.NewTester(padded(func() {
		Steps(steps, 10000, StepsOptions{Week: []int{9120, 12030}, Days: []string{"Fri", "Sat"}})
	}), 400, 400)
	settles(t, tt)
	if !exact(tt, "7,840") || !exact(tt, "2,160 to go") || !exact(tt, "Sat") {
		t.Errorf("under goal: %q", tt.Texts())
	}
	steps.Set(10000)
	tt.Frame()
	settles(t, tt)
	if !exact(tt, "Goal reached") {
		t.Errorf("at goal: %q", tt.Texts())
	}
	panics(t, "label for each", func() { Steps(1, 10, StepsOptions{Week: []int{1, 2}, Days: []string{"Mon"}}) })
	panics(t, "day of -1", func() { Steps(1, 10, StepsOptions{Week: []int{-1}, Days: []string{"Mon"}}) })
}

func TestHeartRateZones(t *testing.T) {
	// 腕带每几秒报一次心率，所以 bpm 挂在信号上：数值、区间字样与拍速都由它派生。
	bpm := ui.NewSignal(72)
	tt := ui.NewTester(padded(func() { HeartRate(bpm, []int{64, 124, 72}, HeartRateOptions{}) }), 400, 400)
	settles(t, tt)
	// 拍速是一条 RepeatForever 的 Keyframes，只要卡片在跑就一直索要帧。
	if !tt.FrameRequested() || !exact(tt, "Resting") || !exact(tt, "64–124 bpm") {
		t.Errorf("resting: pending %v %q", tt.FrameRequested(), tt.Texts())
	}
	bpm.Set(150)
	tt.Frame()
	if !exact(tt, "Cardio") {
		t.Errorf("150 bpm: %q", tt.Texts())
	}
	panics(t, "sample 1 is 300", func() { HeartRate(70, []int{70, 300}, HeartRateOptions{}) })
}

func TestSleepTotals(t *testing.T) {
	spans := []SleepSpan{{Stage: Awake, Minutes: 26}, {Stage: Light, Minutes: 192}, {Stage: Deep, Minutes: 102}, {Stage: REM, Minutes: 106}}
	tt := ui.NewTester(padded(func() {
		Sleep(spans, SleepOptions{Start: time.Date(2026, 10, 24, 23, 10, 0, 0, time.UTC)})
	}), 440, 500)
	settles(t, tt)
	for _, s := range []string{"6h 40m asleep", "26m", "3h 12m", "23:10", "06:16"} {
		if !exact(tt, s) {
			t.Errorf("missing %q: %q", s, tt.Texts())
		}
	}
	panics(t, "within a day", func() { Sleep([]SleepSpan{{Light, 1000}, {Deep, 500}}, SleepOptions{}) })
	panics(t, "needs a stage", func() { Sleep([]SleepSpan{{Stage(9), 10}}, SleepOptions{}) })
}

func TestWaterGlasses(t *testing.T) {
	glasses := 5
	changed := 0
	tt := ui.NewTester(padded(func() {
		// Water 在自己的 handler 里 root.SetChanged()，挂上的 OnChange 就与旧 frame 的
		// Changed() 一样只数用户改动，不数宿主写指针。
		Water(&glasses, 8, WaterOptions{}).OnChange(func() { changed++ })
	}), 400, 400)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Glass 7")
	click(t, tt, "Glass 7")
	click(t, tt, "Add a glass")
	cues(t, before, sound.Pop, sound.Pop, sound.Pop)
	if glasses != 7 || changed != 3 || !exact(tt, "1,750 of 2,000 ml") {
		t.Errorf("glasses %d changed %d: %q", glasses, changed, tt.Texts())
	}
	// 上限得由点满来验：夹取写在按钮自己的 set 里，直接从宿主改数字绕得过它，验不出这个上限。
	// 点到 12 之后加号进 Disabled，再点会返回错误，那一下只用来确认杯数不再往上走。
	for range 5 {
		click(t, tt, "Add a glass")
	}
	_ = tt.Click("Add a glass")
	tt.Frame()
	if glasses != 12 {
		t.Errorf("added past 12: %d", glasses)
	}
	// 宿主从别处把杯数改掉（同步来的记录、撤销回上一格）：水量文本与格子都得跟着挪。
	// 桥只挂 ui.Watch 那一头的写回时，信号听不见这次改动，画面停在装配那一刻。
	seen := changed
	glasses = 3
	settles(t, tt)
	tt.Frame()
	if !exact(tt, "750 of 2,000 ml") || !tt.Checked("Glass 3") || tt.Checked("Glass 4") {
		t.Errorf("宿主写 glasses=3 后: %q glass3=%v glass4=%v", tt.Texts(), tt.Checked("Glass 3"), tt.Checked("Glass 4"))
	}
	if changed != seen {
		t.Errorf("宿主写杯数不该算成用户改动: changed %d, 写之前 %d", changed, seen)
	}
	panics(t, "goal and glasses of 0 to 12", func() { g := 0; Water(&g, 13, WaterOptions{}) })
}

func TestCaloriesLeftAndOver(t *testing.T) {
	// 记一顿饭就该动一次环，所以 eaten 是信号；burned 与 goal 是这一屏的常量。
	eaten := ui.NewSignal(1640)
	tt := ui.NewTester(padded(func() { Calories(eaten, 430, 2100, CaloriesOptions{}) }), 420, 300)
	settles(t, tt)
	if !exact(tt, "890 left") {
		t.Errorf("left: %q", tt.Texts())
	}
	eaten.Set(3430)
	tt.Frame()
	if !exact(tt, "900 over") {
		t.Errorf("over: %q", tt.Texts())
	}
	panics(t, "goal of 1", func() { Calories(1, 1, 0, CaloriesOptions{}) })
}

func TestMacrosShares(t *testing.T) {
	tt := ui.NewTester(padded(func() {
		Macros([3]Macro{{Grams: 92, Goal: 120}, {Grams: 186, Goal: 230}, {Grams: 71, Goal: 65}}, MacrosOptions{})
	}), 400, 400)
	settles(t, tt)
	for _, s := range []string{"21%", "42%", "36%", "71g of 65g"} {
		if !exact(tt, s) {
			t.Errorf("missing %q: %q", s, tt.Texts())
		}
	}
	panics(t, "and a goal", func() { Macros([3]Macro{{1, 0}, {1, 1}, {1, 1}}, MacrosOptions{}) })
}

func TestWorkoutStats(t *testing.T) {
	s := Session{Kind: "Morning run", Icon: "footprints", When: time.Date(2026, 10, 25, 7, 12, 0, 0, time.UTC), Minutes: 42, Calories: 468,
		Kilometers: 7.6, HeartRate: 152}
	tt := ui.NewTester(padded(func() { Workout(s, WorkoutOptions{}) }), 420, 500)
	settles(t, tt)
	for _, w := range []string{"42", "min", "5'32\"", "7.60", "468", "152", "Sun, Oct 25 · 07:12"} {
		if !exact(tt, w) {
			t.Errorf("missing %q: %q", w, tt.Texts())
		}
	}
	// Workout 收的是这一条记录的快照：它不会自己变成另一条记录，所以换一次运动就另起
	// 一个 tester 重画，而不是改宿主变量指望视图跟上。
	yoga := ui.NewTester(padded(func() {
		Workout(Session{Kind: "Yoga", Icon: "flower", When: s.When, Minutes: 75}, WorkoutOptions{})
	}), 420, 500)
	settles(t, yoga)
	if !exact(yoga, "1:15") || exact(yoga, "Pace") || exact(yoga, "Avg heart rate") {
		t.Errorf("yoga: %q", yoga.Texts())
	}
	panics(t, "1 to 1440 minutes", func() {
		Workout(Session{Kind: "a", Icon: "b", When: s.When, Minutes: 30, Kilometers: 0.005}, WorkoutOptions{})
	})
}

func TestCycleDays(t *testing.T) {
	// 跨到明天，指针、区间字样和「还有几天」都得自己走，所以 day 挂在信号上。
	day := ui.NewSignal(12)
	tt := ui.NewTester(padded(func() { Cycle(day, 28, CycleOptions{}) }), 400, 500)
	settles(t, tt)
	if !exact(tt, "Day 12") || !exact(tt, "Fertile") || !exact(tt, "Period in 17 days") {
		t.Errorf("day 12: %q", tt.Texts())
	}
	day.Set(28)
	tt.Frame()
	settles(t, tt)
	if !exact(tt, "Period tomorrow") || !exact(tt, "Luteal") {
		t.Errorf("day 28: %q", tt.Texts())
	}
	day.Set(2)
	tt.Frame()
	settles(t, tt)
	if !exact(tt, "Period") {
		t.Errorf("day 2: %q", tt.Texts())
	}
	panics(t, "21 to 45 days", func() { Cycle(1, 50, CycleOptions{}) })
}

func TestBMIBands(t *testing.T) {
	for _, c := range []struct {
		kg, m       float64
		shown, band string
	}{{66.6, 1.68, "23.5", "Healthy"}, {70.55, 1.68, "24.9", "Healthy"}, {84.7, 1.68, "30.0", "Obese"}, {84.67, 1.68, "29.9", "Overweight"}, {50, 1.7, "17.3", "Underweight"}} {
		tt := ui.NewTester(padded(func() { BMI(c.kg, c.m, BMIOptions{}) }), 400, 300)
		settles(t, tt)
		if !exact(tt, c.shown) || !exact(tt, c.band) {
			t.Errorf("%v kg %v m: %q", c.kg, c.m, tt.Texts())
		}
	}
	panics(t, "0.4 to 2.6 m", func() { BMI(70, 3, BMIOptions{}) })
}

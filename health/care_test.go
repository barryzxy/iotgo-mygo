package health

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestIntervalsRounds(t *testing.T) {
	// 1.0 的 OnClick 是后写覆盖前写，测试再挂一层就会把计时机自己的 handler 摘掉，
	// 所以点击生不生效只好看它的可见后果：按钮换字、阶段走动、cue 响起。
	tt := ui.NewTester(padded(func() {
		Intervals(2*time.Second, time.Second, 2, IntervalsOptions{})
	}), 400, 500)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Start")
	cues(t, before, sound.Tap)
	if !exact(tt, "Pause") {
		t.Errorf("started: %q", tt.Texts())
	}
	tt.Advance(2100 * time.Millisecond)
	if !exact(tt, "Rest") || !exact(tt, "Round 1 of 2") {
		t.Errorf("after work: %q", tt.Texts())
	}
	tt.Advance(time.Second)
	if !exact(tt, "Work") || !exact(tt, "Round 2 of 2") {
		t.Errorf("after rest: %q", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	cues(t, before, sound.Tap, sound.Notify, sound.Notify, sound.Notify)
	if !exact(tt, "Done") {
		t.Errorf("after the last round: %q", tt.Texts())
	}
	before = baseline()
	_ = tt.Click("Start")
	tt.Advance(100 * time.Millisecond)
	cues(t, before)
	click(t, tt, "Reset")
	cues(t, before, sound.Tick)
	if !exact(tt, "Round 1 of 2") || !exact(tt, "0:02") {
		t.Errorf("reset: %q", tt.Texts())
	}
	panics(t, "1 to 50 rounds", func() { Intervals(time.Second, time.Second, 51, IntervalsOptions{}) })
}

func TestBreathePhases(t *testing.T) {
	running := false
	changed := 0
	tt := ui.NewTester(padded(func() {
		// Breathe 在切换的 handler 里 root.SetChanged()，OnChange 数到的就还是用户那一下。
		Breathe(&running, BreatheOptions{}).OnChange(func() { changed++ })
	}), 400, 500)
	settles(t, tt)
	if tt.FrameRequested() || !exact(tt, "Ready when you are") {
		t.Errorf("at rest: %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Start")
	cues(t, before, sound.Tap)
	tt.Frame()
	if !running || changed != 1 || !exact(tt, "Breathe in") || !exact(tt, "4") {
		t.Errorf("started: %q", tt.Texts())
	}
	tt.Advance(4100 * time.Millisecond)
	if !exact(tt, "Hold") || !tt.FrameRequested() {
		t.Errorf("after inhale: %q", tt.Texts())
	}
	tt.Advance(4 * time.Second)
	if !exact(tt, "Breathe out") {
		t.Errorf("after hold: %q", tt.Texts())
	}
	click(t, tt, "Stop")
	settles(t, tt)
	if running || !exact(tt, "Ready when you are") || tt.FrameRequested() {
		t.Errorf("stopped: %q", tt.Texts())
	}
	// 宿主从别处拨到运行（计时器到点、状态从存档里恢复）：文案与那颗按钮得自己开始呼吸。
	// 桥只挂 ui.Watch 那一头的写回时，信号听不见这次改动，画面停在装配那一刻。
	running = true
	settles(t, tt)
	tt.Frame()
	if !exact(tt, "Breathe in") || !exact(tt, "Stop") {
		t.Errorf("宿主写 running=true 后: %q", tt.Texts())
	}
	panics(t, "1 to 60 s", func() { r := false; Breathe(&r, BreatheOptions{Hold: 500 * time.Millisecond}) })
}

func TestMoodPicks(t *testing.T) {
	mood, changed := -1, 0
	tt := ui.NewTester(padded(func() {
		// Mood 在自己的 handler 里 root.SetChanged()，OnChange 与旧 Changed() 一样只数用户改动。
		Mood([]MoodDay{{Label: "Mon", Mood: 3}, {Label: "Tue", Mood: -1}}, &mood, MoodOptions{}).OnChange(func() { changed++ })
	}), 420, 400)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Good")
	click(t, tt, "Good")
	cues(t, before, sound.Select)
	if mood != 3 || changed != 1 {
		t.Errorf("mood %d changed %d", mood, changed)
	}
	// 宿主从别处换一格（从存档恢复、别处也改着同一个状态）：那颗选项得自己亮过来。
	mood = 1
	settles(t, tt)
	tt.Frame()
	if !tt.Checked("Low") || tt.Checked("Good") {
		t.Errorf("宿主写 mood=1 后: Low=%v Good=%v", tt.Checked("Low"), tt.Checked("Good"))
	}
	panics(t, "mood of -1 to 4", func() { m := 5; Mood(nil, &m, MoodOptions{}) })
}

func TestHabitsToggle(t *testing.T) {
	habits := []string{"Stretch", "Read"}
	days := []string{"Fri", "Sat", "Sun"}
	done := [][]bool{{true, true, false}, {false, true, true}}
	tt := ui.NewTester(padded(func() { Habits(habits, days, &done, HabitsOptions{}) }), 460, 400)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Stretch on Sun")
	cues(t, before, sound.Toggle)
	if !done[0][2] || !exact(tt, "3") {
		t.Errorf("toggle: %v %q", done, tt.Texts())
	}
	swapUnderPress(t, tt, "Read on Fri", func() { habits[0], habits[1] = habits[1], habits[0]; done[0], done[1] = done[1], done[0] })
	if done[0][0] || !done[1][0] {
		t.Errorf("a reorder under the press toggled %v", done)
	}
	panics(t, "has 2 marks for 3 days", func() {
		d := [][]bool{{true, true}}
		Habits([]string{"a"}, []string{"x", "y", "z"}, &d, HabitsOptions{})
	})
}

func TestWeightChange(t *testing.T) {
	points := []WeightPoint{{Label: "Aug 2", Value: 68.4}, {Label: "Sep 1", Value: 67.5}, {Label: "Oct 25", Value: 66.6}}
	tt := ui.NewTester(padded(func() { Weight(points, WeightOptions{Goal: 65}) }), 420, 400)
	settles(t, tt)
	for _, s := range []string{"66.6", "-1.8 kg", "Goal 65.0 kg", "Aug 2", "Oct 25"} {
		if !exact(tt, s) {
			t.Errorf("missing %q: %q", s, tt.Texts())
		}
	}
	// Weight 收的是这一段趋势的快照：改 points 到不了已经装配好的视图，补一次称重
	// 就重画一张，跟旧写法每轮重建出的结果一致。
	gain := ui.NewTester(padded(func() {
		Weight([]WeightPoint{{Label: "Aug 2", Value: 68.4}, {Label: "Sep 1", Value: 67.5}, {Label: "Oct 25", Value: 68.8}}, WeightOptions{Goal: 65})
	}), 420, 400)
	settles(t, gain)
	if !exact(gain, "+0.4 kg") {
		t.Errorf("a gain lacks its sign: %q", gain.Texts())
	}
	panics(t, "goal of 0 to 1000", func() { Weight(points, WeightOptions{Goal: 2000}) })
	panics(t, "value of 0 to 1000", func() { Weight([]WeightPoint{{"a", 1}, {"b", -1}}, WeightOptions{}) })
}

func TestMedicationMarks(t *testing.T) {
	doses := []Dose{{Name: "Vitamin D", At: "08:00", Taken: true}, {Name: "Iron", At: "08:00"}, {Name: "Iron", At: "20:00"}}
	changed := 0
	tt := ui.NewTester(padded(func() {
		// Medication 在自己的 handler 里 root.SetChanged()，OnChange 数到的仍是用户那一下。
		Medication(&doses, MedicationOptions{}).OnChange(func() { changed++ })
	}), 420, 400)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Iron at 08:00")
	cues(t, before, sound.Toggle)
	if !doses[1].Taken || changed != 1 || !exact(tt, "2 of 3 taken") {
		t.Errorf("mark: %v %q", doses, tt.Texts())
	}
	swapUnderPress(t, tt, "Iron at 20:00", func() { doses[1], doses[2] = doses[2], doses[1] })
	if doses[1].Taken || !doses[2].Taken {
		t.Errorf("a reorder under the press marked %v", doses)
	}
	// Medication 的行是装配那轮按索引铺的（每行一条信号），宿主换序不会把标签搬到别的
	// 格子上，也就不会把「还没勾的那一格」搬到新位置。补最后一格得重画一张卡。
	all := ui.NewTester(padded(func() { Medication(&doses, MedicationOptions{}) }), 420, 400)
	settles(t, all)
	click(t, all, "Iron at 20:00")
	settles(t, all)
	if !exact(all, "All taken") {
		t.Errorf("all: %q", all.Texts())
	}
	panics(t, "repeated", func() {
		d := []Dose{{Name: "a", At: "1"}, {Name: "a", At: "1"}}
		Medication(&d, MedicationOptions{})
	})
}

func TestMealAndVitals(t *testing.T) {
	tt := ui.NewTester(padded(func() {
		Meal(Dish{Name: "Salmon bowl", Calories: 1640, Protein: 38}, MealOptions{})
	}), 400, 500)
	settles(t, tt)
	if !exact(tt, "1,640 kcal") || !exact(tt, "38g") {
		t.Errorf("meal: %q", tt.Texts())
	}
	panics(t, "nutrients of 0", func() { Meal(Dish{Name: "a", Fat: -1}, MealOptions{}) })
	tt = ui.NewTester(padded(func() {
		Vitals([]Vital{{Name: "Blood pressure", Value: "128/84", Icon: "heart", Range: High}, {Name: "Oxygen", Value: "98", Icon: "wind"}}, VitalsOptions{})
	}), 420, 400)
	settles(t, tt)
	if !exact(tt, "High") || !exact(tt, "Normal") || !exact(tt, "128/84") {
		t.Errorf("vitals: %q", tt.Texts())
	}
	panics(t, "repeated", func() {
		Vitals([]Vital{{"a", "1", "", "heart", InRange}, {"a", "2", "", "heart", Low}}, VitalsOptions{})
	})
}

func TestBodyMapPicks(t *testing.T) {
	region, changed := -1, 0
	tt := ui.NewTester(padded(func() {
		// BodyMap 在自己的 handler 里 root.SetChanged()，OnChange 数到的仍是用户那一下。
		BodyMap(&region, BodyMapOptions{}).OnChange(func() { changed++ })
	}), 400, 500)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Left arm")
	click(t, tt, "Left arm")
	cues(t, before, sound.Select)
	if region != 4 || changed != 1 {
		t.Errorf("region %d changed %d", region, changed)
	}
	r, l := rectOf(t, tt, "Right arm"), rectOf(t, tt, "Left arm")
	if r.X >= l.X {
		t.Error("the right arm should sit on the viewer's left")
	}
	// 宿主从别处换一块区域：芯片与那颗 radio 都得跟着挪，不能停在点过的那一块。
	region = 1
	settles(t, tt)
	tt.Frame()
	if !tt.Checked("Chest") || tt.Checked("Left arm") {
		t.Errorf("宿主写 region=1 后: Chest=%v Left arm=%v", tt.Checked("Chest"), tt.Checked("Left arm"))
	}
	panics(t, "region of -1 to 6", func() { r := 7; BodyMap(&r, BodyMapOptions{}) })
}

func TestGoalStreakRuns(t *testing.T) {
	days := []bool{true, true, true, false, true}
	tt := ui.NewTester(padded(func() { GoalStreak(days, GoalStreakOptions{}) }), 400, 300)
	settles(t, tt)
	if !exact(tt, "1 day in a row") || !exact(tt, "Best 3") {
		t.Errorf("one: %q", tt.Texts())
	}
	// 连着几天达成也是装配那轮的快照，换一段记录就重画一张。
	four := ui.NewTester(padded(func() { GoalStreak([]bool{true, false, true, true, true, true}, GoalStreakOptions{}) }), 400, 300)
	settles(t, four)
	if !exact(four, "4 days in a row") || !exact(four, "Best 4") {
		t.Errorf("four: %q", four.Texts())
	}
	panics(t, "1 to 31 days", func() { GoalStreak(nil, GoalStreakOptions{}) })
}

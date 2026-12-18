package datetime

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

func TestAgenda(t *testing.T) {
	day := time.Date(2026, 3, 4, 9, 0, 0, 0, time.Local)
	events := []Event{{"Standup", day, day.Add(15 * time.Minute)}, {"Review", day.Add(5 * time.Hour), day.Add(6 * time.Hour)},
		{"Retro", day.AddDate(0, 0, 1), day.AddDate(0, 0, 1).Add(time.Hour)}}
	picked, changed := -1, 0
	// 行是装配时给的一份值：1.0 的视图不会自己再读切片，宿主少一条就换份单子重装。
	keep := ui.NewSignal(len(events))
	tt := ui.NewTester(func() {
		ui.DynamicOn(keep.Get, func(int) {
			Agenda("Week", events[:keep.Peek()], &picked, AgendaOptions{}).OnChange(func() { changed++ })
		})
	}, 500, 400)
	if !tt.HasText("Wed, Mar 4, 2026") || !tt.HasText("Thu, Mar 5, 2026") {
		t.Fatalf("day headers %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Review")
	if picked != 1 || changed != 1 {
		t.Errorf("picked %d, changed %d", picked, changed)
	}
	cues(t, before, sound.Tap)
	keep.Set(2)
	settles(t, tt, "Agenda shorter")
	if tt.HasText("Retro") {
		t.Errorf("removed row stayed: %q", tt.Texts())
	}
	// 清空也是一份新单子：空态才看得见。
	none := -1
	empty := ui.NewTester(func() { Agenda("Week", nil, &none, AgendaOptions{}) }, 500, 200)
	if !empty.HasText("Nothing scheduled") {
		t.Errorf("empty %q", empty.Texts())
	}
	twins := []Event{{"Sync", day, day.Add(time.Hour)}, {"Sync", day, day.Add(2 * time.Hour)}, {"Sync", day, day.Add(2 * time.Hour)}}
	p := -1
	tw := ui.NewTester(func() { Agenda("Twins", twins, &p, AgendaOptions{}) }, 500, 300)
	tw.Advance(time.Second)
	if n := len(tw.Texts()); n < 7 {
		t.Errorf("twin events: %d texts %q", n, tw.Texts())
	}
	panics(t, "unsorted", func() {
		render(func() {
			p := -1
			Agenda("x", []Event{{"B", day.Add(time.Hour), day.Add(time.Hour)}, {"A", day, day}}, &p, AgendaOptions{})
		})
	})
}

func TestBirthdayPickerClamps(t *testing.T) {
	date := time.Date(2000, 1, 31, 8, 0, 0, 0, time.Local)
	changed := 0
	// 生日窗是「从今年往回数」：钟停在测试自己的 1970 起跑点上，2000 就落到窗外，
	// 所以这一支把钟摆到 2026 再挂，窗口才包得住 2000。
	now := time.Date(2026, 3, 4, 9, 0, 0, 0, time.Local)
	tt := ui.NewTesterWith(func() {
		BirthdayPicker("Birthday", &date, BirthdayPickerOptions{}).OnChange(func() { changed++ })
	}, 600, 500, ui.TesterOptions{Now: now})
	before := baseline()
	click(t, tt, "Month")
	click(t, tt, "February")
	if !date.Equal(time.Date(2000, 2, 29, 8, 0, 0, 0, time.Local)) || changed != 1 {
		t.Errorf("date %v, changed %d", date, changed)
	}
	cues(t, before, sound.Open, sound.Select, sound.Close)
	if tt.HasText("31") {
		t.Error("February still offers day 31")
	}
	panics(t, "year out of range", func() {
		render(func() {
			d := time.Date(1800, 1, 1, 0, 0, 0, 0, time.Local)
			BirthdayPicker("x", &d, BirthdayPickerOptions{})
		})
	})
}

// 生日日期虽已有宿主镜像，三个下拉仍是初始快照；外写须同步并让后续选择按新日期夹到月末。
func TestBirthdayPickerFollowsHost(t *testing.T) {
	zone := time.FixedZone("Birthday", 8*3600)
	date := time.Date(2000, 1, 31, 8, 9, 10, 11, zone)
	seen, changed := time.Time{}, 0
	now := time.Date(2004, 3, 4, 9, 0, 0, 0, zone)
	tt := ui.NewTesterWith(func() {
		BirthdayPicker("Birthday", &date, BirthdayPickerOptions{Years: 5}).OnChange(func() { changed++; seen = date })
	}, 600, 500, ui.TesterOptions{Now: now})
	before := baseline()
	want := func(d time.Time, month, year, day string, notifications int) {
		t.Helper()
		tt.Advance(100 * time.Millisecond)
		for label, text := range map[string]string{"Month": month, "Year": year, "Day": day} {
			info, ok := tt.AccessByRole(ui.RolePopUpButton, label)
			if !ok || info.Value != text {
				t.Errorf("%s=%q 存在=%v，期望 %q", label, info.Value, ok, text)
			}
		}
		if date != d || changed != notifications {
			t.Errorf("日期=%v 通知=%d，期望 %v/%d", date, changed, d, notifications)
		}
	}
	// 同样有 31 天也必须同步，不能依赖天数变化来重装日下拉。
	date = time.Date(2004, 3, 7, 8, 9, 10, 11, zone)
	want(date, "March", "2004", "7", 0)
	date = time.Date(2000, 2, 29, 8, 9, 10, 11, zone)
	want(date, "February", "2000", "29", 0)
	cues(t, before)
	click(t, tt, "Year")
	click(t, tt, "2001")
	expected := time.Date(2001, 2, 28, 8, 9, 10, 11, zone)
	want(expected, "February", "2001", "28", 1)
	if seen != expected {
		t.Errorf("通知读到旧日期 %v，期望 %v", seen, expected)
	}
	cues(t, before, sound.Open, sound.Select, sound.Close)
	if got := tt.Untracked(); len(got) != 0 {
		t.Errorf("未跟踪读数: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Errorf("不再运行的效应: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) != 0 {
		t.Errorf("越界信号写入: %v", got)
	}
}

func TestDateWheelClamps(t *testing.T) {
	date := time.Date(2026, 1, 31, 8, 0, 0, 0, time.Local)
	// 年份窗默认从「今年」往回数一百年，钟停在 1970 的测试起跑点上就包不住
	// 2026，所以这里把钟摆在同一年再挂。
	now := time.Date(2026, 3, 4, 9, 0, 0, 0, time.Local)
	tt := ui.NewTesterWith(func() { DateWheel("Date", &date, DateWheelOptions{}) }, 600, 400,
		ui.TesterOptions{Now: now})
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Advance(time.Second)
	if !date.Equal(time.Date(2026, 2, 28, 8, 0, 0, 0, time.Local)) {
		t.Errorf("date %v", date)
	}
	cues(t, before, sound.Tick)
	panics(t, "year out of range", func() {
		render(func() {
			d := time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local)
			DateWheel("x", &d, DateWheelOptions{First: 1990, Last: 2000})
		})
	})
}

func TestRecurrence(t *testing.T) {
	rule := Rule{Every: 1, Unit: UnitDay}
	tt := ui.NewTester(func() { Recurrence("Repeat", &rule, RecurrenceOptions{}) }, 600, 400)
	if !tt.HasText("Every day") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Increase Interval")
	click(t, tt, "Unit")
	click(t, tt, "Weeks")
	tt.Advance(time.Second)
	click(t, tt, "Monday")
	if rule.Every != 2 || rule.Unit != UnitWeek || !rule.Days[time.Monday] {
		t.Errorf("rule %+v", rule)
	}
	if !tt.HasText("Every 2 weeks on Mon") {
		t.Errorf("summary %q", tt.Texts())
	}
	cues(t, before, sound.Tick, sound.Open, sound.Select, sound.Close, sound.Toggle)
	panics(t, "zero interval", func() {
		render(func() { Recurrence("x", &Rule{Unit: UnitDay}, RecurrenceOptions{}) })
	})
}

func TestBusinessHours(t *testing.T) {
	var week [7]Hours
	week[time.Monday] = Hours{true, 9 * time.Hour, 17 * time.Hour}
	changed := 0
	tt := ui.NewTester(func() {
		BusinessHours("Hours", &week, BusinessHoursOptions{}).OnChange(func() { changed++ })
	}, 600, 600)
	before := baseline()
	click(t, tt, "Tuesday")
	if !week[time.Tuesday].Open {
		t.Error("Tuesday did not open")
	}
	// 时间框的标签挂在外壳上，外壳自己不吃点击，吃点击的是里面的时/分格子；
	// 点「9」就落在时格上，接着的 Up 才是往前走一格。
	click(t, tt, "9")
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if from := week[time.Monday].From; from != 10*time.Hour && from != 9*time.Hour+time.Minute || changed != 2 {
		t.Errorf("Monday opens %v, changed %d", week[time.Monday].From, changed)
	}
	cues(t, before, sound.Toggle, sound.Tick)
	panics(t, "a day past 24 h", func() {
		render(func() {
			var w [7]Hours
			w[0].To = 25 * time.Hour
			BusinessHours("x", &w, BusinessHoursOptions{})
		})
	})
}

func TestHolidayListMarksToday(t *testing.T) {
	// 单子挂载前就备好：1.0 的视图只装配一轮，之后改切片它看不见。
	noon := time.Date(2026, 3, 4, 12, 0, 0, 0, time.Local)
	list := []Holiday{{"Founders", noon.AddDate(0, 0, -3)}, {"Picnic", tomorrow(noon).Add(9 * time.Hour)}}
	tt := ui.NewTesterWith(func() { HolidayList("Holidays", list, HolidayListOptions{}) }, 500, 300, ui.TesterOptions{Now: noon})
	settles(t, tt, "HolidayList")
	if tt.HasText("Today") {
		t.Error("no holiday is today yet")
	}
	// 走过午夜：守夜的哨兵按明天零点醒来，「今天」那枚才落到 Picnic 上。
	tt.Advance(tomorrow(noon).Sub(noon) + time.Second)
	if !tt.HasText("Today") {
		t.Error("the mark did not move to the new day")
	}
	panics(t, "no holidays", func() { render(func() { HolidayList("x", nil, HolidayListOptions{}) }) })
}

func TestWeekStrip(t *testing.T) {
	day := time.Date(2026, 3, 4, 9, 30, 0, 0, time.Local)
	changed := 0
	tt := ui.NewTester(func() {
		WeekStrip("Week", &day).OnChange(func() { changed++ })
	}, 600, 120)
	before := baseline()
	click(t, tt, "Fri, Mar 6, 2026")
	if !day.Equal(time.Date(2026, 3, 6, 9, 30, 0, 0, time.Local)) || changed != 1 {
		t.Errorf("day %v, changed %d", day, changed)
	}
	if !tt.FrameRequested() {
		t.Error("the mark did not slide")
	}
	cues(t, before, sound.Select)
	settles(t, tt, "WeekStrip")
}

func TestCronField(t *testing.T) {
	fields := [5]string{"30", "9", "*", "*", "1-5"}
	tt := ui.NewTester(func() { CronField("Schedule", &fields, CronFieldOptions{}) }, 600, 200)
	if !tt.HasText("Minute 30, Hour 9, Weekday 1-5") {
		t.Fatalf("summary %q", tt.Texts())
	}
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Type("x")
	tt.Frame()
	if fields[1] == "9" || !tt.HasText("Check the Hour field") {
		t.Errorf("hour %q, texts %q", fields[1], tt.Texts())
	}
	cues(t, before, sound.Tick)
	for _, c := range []struct {
		f      string
		lo, hi int
		ok     bool
	}{{"*", 0, 59, true}, {"*/15", 0, 59, true}, {"1,2,3", 0, 59, true}, {"1-5/2", 0, 6, true},
		{"5-1", 0, 6, false}, {"60", 0, 59, false}, {"", 0, 59, false}, {"*/0", 0, 59, false}, {"a", 0, 59, false}, {"0", 1, 31, false}} {
		if cronValid(c.f, c.lo, c.hi) != c.ok {
			t.Errorf("cronValid(%q, %d, %d) = %v", c.f, c.lo, c.hi, !c.ok)
		}
	}
}

func TestDateNav(t *testing.T) {
	// 钟从三月三十一日九点起走：点「Today」落到哪一刻，都还在这天里。
	start := time.Date(2026, 3, 31, 9, 0, 0, 0, time.Local)
	day := start
	changed := 0
	tt := ui.NewTesterWith(func() {
		DateNav(&day, DateNavOptions{Unit: UnitMonth}).OnChange(func() { changed++ })
	}, 600, 120, ui.TesterOptions{Now: start})
	if !tt.HasText("March 2026") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Next")
	if !day.Equal(time.Date(2026, 4, 30, 9, 0, 0, 0, time.Local)) || !tt.FrameRequested() {
		t.Errorf("next month: %v, sliding %v", day, tt.FrameRequested())
	}
	settles(t, tt, "DateNav")
	if !tt.HasText("April 2026") {
		t.Errorf("label %q", tt.Texts())
	}
	click(t, tt, "Today")
	if !sameDay(day, start) || changed != 2 {
		t.Errorf("today: %v, changed %d", day, changed)
	}
	cues(t, before, sound.Tap, sound.Tap)
	panics(t, "unknown unit", func() {
		render(func() { DateNav(&day, DateNavOptions{Unit: 9}) })
	})
}

func TestTimeSlots(t *testing.T) {
	day := time.Date(2026, 3, 4, 9, 0, 0, 0, time.Local)
	slots := []time.Time{day, day.Add(30 * time.Minute), day.Add(time.Hour)}
	var selected time.Time
	var ten string
	tt := ui.NewTester(func() {
		ten = i18n.FormatDate(locale(), slots[2], i18n.DateOptions{Skeleton: "jm"})
		TimeSlots("Slots", slots, slots[1:2], &selected)
	}, 500, 120)
	before := baseline()
	click(t, tt, ten)
	if !selected.Equal(slots[2]) {
		t.Errorf("selected %v", selected)
	}
	cues(t, before, sound.Select)
	panics(t, "unlisted selection", func() {
		render(func() { s := day.Add(time.Minute); TimeSlots("x", slots, nil, &s) })
	})
	panics(t, "no slots", func() {
		render(func() { var s time.Time; TimeSlots("x", nil, nil, &s) })
	})
	panics(t, "taken yesterday", func() {
		render(func() { var s time.Time; TimeSlots("x", slots, []time.Time{day.AddDate(0, 0, -1)}, &s) })
	})
	panics(t, "repeated slot", func() {
		render(func() { var s time.Time; TimeSlots("x", []time.Time{day, day.In(time.UTC)}, nil, &s) })
	})
	early := time.Date(2026, 11, 1, 1, 30, 0, 0, time.FixedZone("EDT", -4*3600))
	twice := []time.Time{early, early.Add(time.Hour).In(time.FixedZone("EST", -5*3600))}
	var second time.Time
	tw := ui.NewTester(func() { TimeSlots("Night", twice, nil, &second) }, 500, 120)
	tw.Key(0, ui.KeyTab)
	tw.Key(0, ui.KeyRight)
	tw.Frame()
	if !second.Equal(twice[1]) {
		t.Errorf("same-label slots: picked %v, want %v", second, twice[1])
	}
}

func TestDurationPicker(t *testing.T) {
	d := 90 * time.Minute
	tt := ui.NewTester(func() { DurationPicker("Length", &d, DurationPickerOptions{}) }, 600, 120)
	if !tt.HasText("1 h") || !tt.HasText("30 min") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Increase Minutes")
	click(t, tt, "Decrease Hours")
	if d != 35*time.Minute {
		t.Errorf("duration %v", d)
	}
	cues(t, before, sound.Tick, sound.Tick)
	panics(t, "off the step", func() {
		render(func() { x := 93 * time.Minute; DurationPicker("x", &x, DurationPickerOptions{}) })
	})
}

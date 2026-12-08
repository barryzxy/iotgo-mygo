package datetime

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tally counts pixels near col in r, or everywhere.
func tally(tt *ui.Tester, r ui.Rect, col style.Color) int {
	img := tt.Image()
	b := img.Bounds()
	if r == (ui.Rect{}) {
		r = ui.Rect{W: float32(b.Dx()), H: float32(b.Dy())}
	}
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			if absInt(int(p.R)-int(col.R)) < 12 && absInt(int(p.G)-int(col.G)) < 12 && absInt(int(p.B)-int(col.B)) < 12 {
				n++
			}
		}
	}
	return n
}

func absInt(n int) int { return max(n, -n) }

func TestTimeAgo(t *testing.T) {
	// 钟停在固定一刻，每档各挂一次：字由 at 与钟的差算出，1.0 的视图只装配一轮，
	// 所以「挂载后再改 at」在这轮迁移里换成「挂载时就给对」。
	base := clockStart()
	for _, c := range []struct {
		ago  time.Duration
		want string
	}{{90 * time.Second, "1 min ago"}, {3 * time.Hour, "3 h ago"}, {50 * time.Hour, "2 d ago"}, {-time.Hour, "just now"}} {
		tt := ui.NewTesterWith(func() { TimeAgo(base.Add(-c.ago), TimeAgoOptions{}) }, 300, 60, ui.TesterOptions{Now: base})
		if !tt.HasText(c.want) {
			t.Errorf("%v ago: %q, want %q", c.ago, tt.Texts(), c.want)
		}
	}
	// 一档一档换字：走到下一分钟，1 分变 2 分。
	tick := ui.NewTesterWith(func() { TimeAgo(base.Add(-90*time.Second), TimeAgoOptions{}) }, 300, 60, ui.TesterOptions{Now: base})
	if !tick.HasText("1 min ago") {
		t.Fatalf("90 s: %q", tick.Texts())
	}
	tick.Advance(31 * time.Second)
	if !tick.HasText("2 min ago") {
		t.Errorf("121 s: %q", tick.Texts())
	}
	// 过了一周就交给日期。
	old := ui.NewTesterWith(func() { TimeAgo(base.AddDate(0, 0, -30), TimeAgoOptions{}) }, 300, 60, ui.TesterOptions{Now: base})
	if old.HasText("30 d ago") {
		t.Error("a month ago reads as days")
	}
	// 文案可换。
	own := ui.NewTesterWith(func() { TimeAgo(base.Add(-5*time.Minute), TimeAgoOptions{Minutes: "vor %d Min."}) },
		300, 60, ui.TesterOptions{Now: base})
	if !own.HasText("vor 5 Min.") {
		t.Errorf("copy: %q", own.Texts())
	}
	panics(t, "zero time", func() { render(func() { TimeAgo(time.Time{}, TimeAgoOptions{}) }) })
}

func TestDatePill(t *testing.T) {
	// 换日子的是宿主：把日子放信号里，换一天就重装一次，交叉淡入淡出才有得看。
	day := ui.NewSignal(time.Date(2026, 3, 4, 9, 0, 0, 0, time.Local))
	tt := ui.NewTester(func() {
		ui.DynamicOn(day.Get, func(time.Time) { DatePill(day.Peek()) })
	}, 300, 60)
	if !tt.HasText("Wed") || !tt.HasText("4") {
		t.Fatalf("texts %q", tt.Texts())
	}
	day.Set(time.Date(2026, 3, 5, 9, 0, 0, 0, time.Local))
	if !tt.FrameRequested() {
		t.Error("change did not cross-fade")
	}
	settles(t, tt, "DatePill")
	if !tt.HasText("Thu") || !tt.HasText("5") {
		t.Errorf("after change %q", tt.Texts())
	}
}

func TestDueChipTint(t *testing.T) {
	th := ui.LightTheme()
	base := time.Date(2026, 3, 4, 12, 0, 0, 0, time.Local)
	// 十天开外不点灯：远的那天只是普通底色。
	far := ui.NewTesterWith(func() { DueChip(base.AddDate(0, 0, 10), DueChipOptions{}) }, 300, 60, ui.TesterOptions{Now: base})
	far.Advance(time.Second)
	if tally(far, ui.Rect{}, th.Warning) > 0 || tally(far, ui.Rect{}, th.Danger) > 0 {
		t.Error("a far date is tinted")
	}
	// 明天是警告；过了它那天的午夜，自己转成逾期。
	soon := ui.NewTesterWith(func() { DueChip(base.AddDate(0, 0, 1), DueChipOptions{}) }, 300, 60, ui.TesterOptions{Now: base})
	soon.Advance(time.Second)
	if tally(soon, ui.Rect{}, th.Warning) < 50 {
		t.Error("tomorrow is not warning")
	}
	soon.Advance(49 * time.Hour)
	if tally(soon, ui.Rect{}, th.Danger) < 50 {
		t.Error("the day after did not turn overdue on its own")
	}
	panics(t, "negative Soon", func() { render(func() { DueChip(time.Now(), DueChipOptions{Soon: -1}) }) })
}

func TestDeadlineBadge(t *testing.T) {
	base := time.Date(2026, 3, 4, 12, 0, 0, 0, time.Local)
	ahead := ui.NewTesterWith(func() { DeadlineBadge(base.AddDate(0, 0, 3), DeadlineBadgeOptions{}) }, 300, 60,
		ui.TesterOptions{Now: base})
	if !ahead.HasText("In 3 d") {
		t.Errorf("ahead: %q", ahead.Texts())
	}
	settles(t, ahead, "badge ahead")
	today := ui.NewTesterWith(func() { DeadlineBadge(base, DeadlineBadgeOptions{}) }, 300, 60, ui.TesterOptions{Now: base})
	if !today.HasText("Due today") {
		t.Errorf("today: %q", today.Texts())
	}
	// 逾期那支自己呼吸：不等谁推，帧就一直跟着脉搏要下去。
	late := ui.NewTesterWith(func() { DeadlineBadge(base.AddDate(0, 0, -1), DeadlineBadgeOptions{}) }, 300, 60,
		ui.TesterOptions{Now: base})
	late.Advance(2 * time.Second)
	if !late.HasText("Overdue") || !late.FrameRequested() {
		t.Errorf("overdue: %q, pulsing %v", late.Texts(), late.FrameRequested())
	}
}

func TestDateBadgeFlips(t *testing.T) {
	// 叶子按日子做键：宿主换一天就换一片叶子，翻转由新叶子自己播。
	day := ui.NewSignal(time.Date(2026, 3, 4, 0, 0, 0, 0, time.Local))
	tt := ui.NewTester(func() {
		ui.DynamicOn(day.Get, func(time.Time) { DateBadge(day.Peek()) })
	}, 200, 120)
	settles(t, tt, "DateBadge")
	if !tt.HasText("Mar") || !tt.HasText("4") {
		t.Fatalf("texts %q", tt.Texts())
	}
	r := find(t, tt, "Mar 4, 2026")
	rest := tally(tt, r, ui.LightTheme().Accent)
	day.Set(time.Date(2026, 4, 5, 0, 0, 0, 0, time.Local))
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	if mid := tally(tt, r, ui.LightTheme().Accent); mid >= rest {
		t.Errorf("leaf did not turn: header %d of %d pixels", mid, rest)
	}
	settles(t, tt, "flip")
	if !tt.HasText("Apr") || !tt.HasText("5") || tt.HasText("Mar") {
		t.Errorf("after flip %q", tt.Texts())
	}
}

func TestAgeTurnsOnBirthday(t *testing.T) {
	// 生日在挂载时就是知道的值；满年数由一支等到生日零点的闹钟自己往前推。
	now := clockStart()
	next := tomorrow(now)
	birth := time.Date(next.Year()-30, next.Month(), next.Day(), 0, 0, 0, 0, time.Local)
	tt := ui.NewTester(func() { Age(birth, AgeOptions{}) }, 300, 80)
	if !tt.HasText("29") || !tt.HasText("years") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Advance(next.Sub(now) + time.Second)
	if !tt.HasText("30") {
		t.Errorf("birthday passed: %q", tt.Texts())
	}
	panics(t, "future birth", func() { render(func() { Age(time.Now().AddDate(1, 0, 0), AgeOptions{}) }) })
}

func TestMoonPhaseLit(t *testing.T) {
	th := ui.LightTheme()
	for _, c := range []struct {
		days        float64
		name        string
		left, right bool
	}{{0, "New moon", false, false}, {synodic / 4, "First quarter", false, true},
		{synodic / 2, "Full moon", true, true}, {synodic * 3 / 4, "Last quarter", true, false}} {
		day := newMoon.Add(time.Duration(c.days * 24 * float64(time.Hour)))
		tt := ui.NewTester(func() { MoonPhase(day, MoonPhaseOptions{}) }, 200, 200)
		settles(t, tt, c.name)
		r := find(t, tt, c.name)
		side := func(dx float32) bool {
			return tally(tt, ui.Rect{X: r.X + r.W/2 + dx - 2, Y: r.Y + r.H/2 - 2, W: 4, H: 4}, th.Warning) > 8
		}
		if side(-r.W/4) != c.left || side(r.W/4) != c.right {
			t.Errorf("%s: left lit %v, right lit %v", c.name, side(-r.W/4), side(r.W/4))
		}
	}
}

func TestSunArcSun(t *testing.T) {
	th := ui.LightTheme()
	base := time.Date(2026, 3, 4, 12, 0, 0, 0, time.Local)
	// 标签按格式化用的 locale 拼，locale 只能在窗口里问；挂载时顺手抄出来。
	arc := func(rise, set time.Time) (*ui.Tester, string) {
		var label string
		tt := ui.NewTesterWith(func() {
			label = i18n.FormatDate(locale(), rise, i18n.DateOptions{Skeleton: "jm"}) + " – " +
				i18n.FormatDate(locale(), set, i18n.DateOptions{Skeleton: "jm"})
			SunArc(rise, set)
		}, 400, 200, ui.TesterOptions{Now: base})
		return tt, label
	}
	// 正午：太阳在弧顶。
	rise, set := base.Add(-time.Hour), base.Add(time.Hour)
	tt, label := arc(rise, set)
	r := find(t, tt, label)
	pad, h := th.Space(3), th.Space(24)
	rad := min(r.W/2-pad, h-2*pad)
	cx, cy := r.X+r.W/2, r.Y+h-pad
	if tally(tt, ui.Rect{X: cx - 2, Y: cy - rad - 2, W: 4, H: 4}, th.Warning) < 8 {
		t.Error("midday sun is not at the top")
	}
	// 日出之前：太阳在左端歇着，颜色也收了。
	rise, set = base.Add(time.Hour), base.Add(2*time.Hour)
	up, _ := arc(rise, set)
	settles(t, up, "SunArc")
	if tally(up, ui.Rect{X: cx - rad - 2, Y: cy - 2, W: 4, H: 4}, th.TextMuted) < 8 {
		t.Error("before sunrise the sun is not resting at the left")
	}
	noon := base
	panics(t, "sunset at sunrise", func() { render(func() { SunArc(noon, noon) }) })
	panics(t, "sunset first", func() { render(func() { SunArc(noon, noon.Add(-time.Hour)) }) })
}

func TestDayProgress(t *testing.T) {
	// 钟从正午起走：字是「过了这一天的百分之几」，跨一格百分比才换一次。
	base := time.Date(2026, 3, 4, 12, 0, 0, 0, time.Local)
	start := time.Date(base.Year(), base.Month(), base.Day(), 0, 0, 0, 0, base.Location())
	length := tomorrow(base).Sub(start)
	// 百分比按格式化用的 locale 写，locale 只能在窗口里问；挂载时顺手记下。
	var loc string
	percent := func(n int64) string {
		return fmt.Sprintf("%s of the day", i18n.FormatNumber(loc, float64(n)/100, i18n.NumberOptions{Percent: true}))
	}
	tt := ui.NewTesterWith(func() {
		loc = locale()
		DayProgress("Today", DayProgressOptions{})
	}, 400, 100, ui.TesterOptions{Now: base})
	if !tt.HasText(percent(int64(base.Sub(start) * 100 / length))) {
		t.Fatalf("texts %q", tt.Texts())
	}
	// 走一刻钟，跨过一格：字跟着那一格换。
	later := int64(base.Add(15*time.Minute).Sub(start) * 100 / length)
	tt.Advance(15 * time.Minute)
	if !tt.HasText(percent(later)) {
		t.Errorf("15 min on: %q, want %q", tt.Texts(), percent(later))
	}
}

func TestDayProgressStillBetweenPercents(t *testing.T) {
	base := clockStart()
	start := time.Date(base.Year(), base.Month(), base.Day(), 0, 0, 0, 0, base.Location())
	length := tomorrow(base).Sub(start)
	// 下一格百分比的位置：挨得太近就先走过它，免得静止时正对着一格。
	next := start.Add((length*(base.Sub(start)*100/length+1) + 99) / 100)
	tt := ui.NewTester(func() { DayProgress("Today", DayProgressOptions{}) }, 400, 100)
	if next.Sub(base) < 3*time.Second {
		tt.Advance(next.Sub(base) + time.Second)
	}
	settles(t, tt, "DayProgress")
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if tt.FrameRequested() {
		t.Error("the bar moved between whole percents")
	}
}

func TestFiscalYearFills(t *testing.T) {
	accent := ui.LightTheme().Accent
	// 起点挂上就是定值：三种「财年走到哪了」各挂一次，比点亮的像素。
	lit := func(start time.Time) int {
		tt := ui.NewTester(func() { FiscalYear("FY", start, FiscalYearOptions{}) }, 400, 100)
		settles(t, tt, "FiscalYear")
		return tally(tt, ui.Rect{}, accent)
	}
	month := monthOf(clockStart())
	done, part, none := lit(month.AddDate(-2, 0, 0)), lit(month.AddDate(0, -4, 0)), lit(month.AddDate(0, 1, 0))
	if none != 0 || part <= done/4 || part >= done/2 {
		t.Errorf("accent pixels: ended %d, four months in %d, not begun %d", done, part, none)
	}
	panics(t, "mid-month start", func() {
		render(func() { FiscalYear("FY", month.AddDate(0, 0, 3), FiscalYearOptions{}) })
	})
}

func TestCalendarHeat(t *testing.T) {
	counts := make([]int, 30)
	counts[10] = 4
	from := time.Date(2026, 3, 1, 0, 0, 0, 0, time.Local)
	lead, loc := 0, ""
	tt := ui.NewTester(func() {
		c := ui.Current()
		lead, loc = (int(from.Weekday())-int(c.Region().Peek().FirstWeekday)+7)%7, locale()
		CalendarHeat("Commits", from, counts, CalendarHeatOptions{})
	}, 400, 200)
	r := find(t, tt, "Commits")
	tt.Advance(50 * time.Millisecond)
	if !tt.FrameRequested() {
		t.Error("cells did not sweep in")
	}
	settles(t, tt, "CalendarHeat")
	th := ui.LightTheme()
	cell := th.Space(2.5) + th.Space(0.5)
	at := func(i int) (float32, float32) {
		return r.X + float32((lead+i)/7)*cell + 4, r.Y + float32((lead+i)%7)*cell + 4
	}
	x, y := at(10)
	if tally(tt, ui.Rect{X: x - 1, Y: y - 1, W: 2, H: 2}, th.Accent) == 0 {
		t.Error("the busiest day is not full accent")
	}
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Frame()
	want := fmt.Sprintf("4 on %s", i18n.FormatDate(loc, from.AddDate(0, 0, 10), i18n.DateOptions{Skeleton: "yMMMd"}))
	if !tt.HasText(want) {
		t.Errorf("hover caption %q, want %q", tt.Texts(), want)
	}
	panics(t, "negative count", func() {
		render(func() { CalendarHeat("x", from, []int{-1}, CalendarHeatOptions{}) })
	})
}

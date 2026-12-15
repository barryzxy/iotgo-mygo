package project

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTimelineStationaryTrack(t *testing.T) {
	tasks := []TimelineTask{{Title: "Task", Start: 0.1, End: 0.11}}
	tt := ui.NewTester(padded(func() { Timeline(&tasks, TimelineOptions{}) }), 700, 220)
	settles(t, tt)
	r, _ := tt.Find("Task")
	before := baseline()
	x, y := r.X+r.W+50, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Release(ui.Point{X: x, Y: y})
	tt.Frame()
	if tasks[0].End != 0.11 {
		t.Errorf("stationary press resized to %v", tasks[0].End)
	}
	cues(t, before)
}

func TestBoardDuplicateSourceIndex(t *testing.T) {
	lanes := []Lane{{Title: "A", Cards: []Task{{ID: "f1", Title: "Fix"}, {ID: "o", Title: "Other"}, {ID: "f3", Title: "Fix"}}}, {Title: "B"}}
	tt := ui.NewTester(padded(func() { Board(&lanes, BoardOptions{}) }), 700, 400)
	settles(t, tt)
	var r ui.Rect
	first, _ := tt.Find("Fix")
	other, _ := tt.Find("Other")
	r = other
	r.Y = other.Y + (other.Y - first.Y)
	zone, _ := tt.Find("B")
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: zone.X + zone.W/2, Y: zone.Y + zone.H + 20})
	tt.Release(ui.Point{X: zone.X + zone.W/2, Y: zone.Y + zone.H + 20})
	tt.Frame()
	if len(lanes[0].Cards) != 2 || lanes[0].Cards[0].ID != "f1" || lanes[0].Cards[1].ID != "o" || lanes[1].Cards[0].ID != "f3" {
		t.Errorf("wrong duplicate removed: %v", lanes[0].Cards)
	}
}

func TestSprintHeaderNextChange(t *testing.T) {
	now := testerNow()
	midnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	start, end := now.Add(-24*time.Hour), midnight.AddDate(0, 0, 1).Add(time.Hour)
	tt := ui.NewTester(padded(func() {
		SprintHeader("Sprint 1", start, end, SprintHeaderOptions{})
	}), 500, 180)
	tt.Frame()
	if !tt.HasText("2 days left") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Advance(midnight.Sub(now) + time.Minute)
	if !tt.HasText("1 day left") {
		t.Errorf("after midnight: texts %q", tt.Texts())
	}
	// 跨过午夜只推了一段固定的钟点，不能像 settles 那样排空动画，巡检断言补在收尾。
	quiet(t, tt)
}

func TestTimeTrackerResume(t *testing.T) {
	running, total := false, time.Duration(0)
	tt := ui.NewTester(padded(func() { TimeTracker(&running, &total, TimeTrackerOptions{}) }), 500, 180)
	settles(t, tt)
	click(t, tt, "Start")
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Stop")
	previous := total
	tt.Advance(time.Second)
	// 1.0 的视图只装配一次：宿主把 running 拨真，得重搭一个才看得见。
	running = true
	resume := ui.NewTester(padded(func() { TimeTracker(&running, &total, TimeTrackerOptions{}) }), 500, 180)
	// 只画一帧：settles 会推进两秒，那段时间算进新开的这一轮，读数就超了。
	resume.Frame()
	resume.Advance(100 * time.Millisecond)
	click(t, resume, "Stop")
	if total > previous+time.Second {
		t.Errorf("resumed total %v previous %v", total, previous)
	}
	// 第二轮不能走 settles（会把补开的时间算进去），但早先那个 tt 的水位足够低，
	// 收尾巡检它能连带看着 resume 记下的一切。
	quiet(t, tt)
}

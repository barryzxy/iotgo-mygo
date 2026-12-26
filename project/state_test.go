package project

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestTimelineStationaryTrack(t *testing.T) {
	tasks := []TimelineTask{{Title: "Task", Start: 0.1, End: 0.11}}
	tt := uitest.Open(t, padded(func() { Timeline(&tasks, TimelineOptions{}) }), 700, 220)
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
	tt := uitest.Open(t, padded(func() { Board(&lanes, BoardOptions{}) }), 700, 400)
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
	tt := uitest.Open(t, padded(func() {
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
	tt := uitest.Open(t, padded(func() { TimeTracker(&running, &total, TimeTrackerOptions{}) }), 500, 180)
	settles(t, tt)
	click(t, tt, "Start")
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Stop")
	previous := total
	tt.Advance(time.Second)
	// 宿主在别处把 running 拨真，同一轮视图就得跑起来，而且起跑时刻要重取：
	// 沿用上一轮的话，停机前那一段会被再算一遍；旧的写法得重搭一个才看得到。
	running = true
	tt.Advance(100 * time.Millisecond)
	if !tt.HasExactText("Running") || tt.HasText("-") {
		t.Errorf("宿主拉起后 texts %q", tt.Texts())
	}
	click(t, tt, "Stop")
	if total > previous+time.Second {
		t.Errorf("resumed total %v previous %v", total, previous)
	}
	quiet(t, tt)
}

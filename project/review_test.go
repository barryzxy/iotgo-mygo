package project

import (
	"math"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestBoardSameColumnAndDuplicates(t *testing.T) {
	lanes := []Lane{{Title: "Todo", Cards: []Task{{ID: "f1", Title: "Fix"}}}, {Title: "Doing", Cards: []Task{{ID: "f2", Title: "Fix"}}}, {Title: "Review"}}
	tt := uitest.Open(t, padded(func() { Board(&lanes, BoardOptions{}) }), 700, 400)
	settles(t, tt)
	click(t, tt, "Add card")
	click(t, tt, "Add card")
	r, _ := tt.Find("Fix")
	zone, _ := tt.Find("Todo")
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: zone.X + zone.W/2, Y: zone.Y + zone.H + 20})
	tt.Release(ui.Point{X: zone.X + zone.W/2, Y: zone.Y + zone.H + 20})
	tt.Frame()
	if len(lanes[0].Cards) != 3 || lanes[0].Cards[0].ID != "f1" || lanes[1].Cards[0].ID != "f2" {
		t.Errorf("same-column state %v", lanes)
	}
}

func TestBoardSourceIdentity(t *testing.T) {
	lanes := []Lane{{Title: "A", Cards: []Task{{ID: "a", Title: "Fix"}}}, {Title: "B", Cards: []Task{{ID: "b", Title: "Fix"}}}, {Title: "C"}}
	tt := uitest.Open(t, padded(func() { Board(&lanes, BoardOptions{}) }), 700, 400)
	settles(t, tt)
	r, _ := tt.Find("Fix")
	zone, _ := tt.Find("C")
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: zone.X + zone.W/2, Y: zone.Y + zone.H + 20})
	tt.Release(ui.Point{X: zone.X + zone.W/2, Y: zone.Y + zone.H + 20})
	tt.Frame()
	if len(lanes[0].Cards) != 0 || len(lanes[1].Cards) != 1 || len(lanes[2].Cards) != 1 || lanes[2].Cards[0].ID != "a" {
		t.Errorf("wrong source moved: %v", lanes)
	}
}

func TestTimelineClickNoChange(t *testing.T) {
	tasks := []TimelineTask{{Title: "Task", Start: 0.1, End: 0.11}}
	tt := uitest.Open(t, padded(func() { Timeline(&tasks, TimelineOptions{}) }), 700, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Task")
	if tasks[0].End != 0.11 {
		t.Errorf("click resized to %v", tasks[0].End)
	}
	cues(t, before)
}

func TestTimeTrackerInitialRunning(t *testing.T) {
	running, total := true, time.Duration(0)
	tt := uitest.Open(t, padded(func() { TimeTracker(&running, &total, TimeTrackerOptions{}) }), 500, 180)
	settles(t, tt)
	click(t, tt, "Stop")
	if total > 3*time.Second {
		t.Errorf("initial running total %v", total)
	}
}

func TestTimeTrackerOverflow(t *testing.T) {
	running, total := false, time.Duration(math.MaxInt64-1)
	tt := uitest.Open(t, padded(func() { TimeTracker(&running, &total, TimeTrackerOptions{}) }), 500, 180)
	settles(t, tt)
	click(t, tt, "Start")
	tt.Advance(2 * time.Millisecond)
	defer func() {
		if recover() == nil {
			t.Error("expected overflow panic")
		}
	}()
	click(t, tt, "Stop")
}

func TestAssigneeUnicode(t *testing.T) {
	selected := -1
	tt := uitest.Open(t, padded(func() { Assignee([]string{"张三"}, &selected, AssigneeOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("张") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestIssueCardPriority(t *testing.T) {
	issue := Issue{Key: "UI-1", Title: "Ship UI", Type: "Story", Priority: Urgent}
	tt := uitest.Open(t, padded(func() {
		IssueCard(issue, IssueCardOptions{Urgent: "Critical"})
	}), 500, 180)
	settles(t, tt)
	if !tt.HasText("Critical") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestIssueHeaderStatus(t *testing.T) {
	action := IssueNone
	issue := Issue{Key: "UI-1", Title: "Ship UI", Type: "Story", Priority: High}
	tt := uitest.Open(t, padded(func() {
		IssueHeader(issue, Doing, &action, IssueHeaderOptions{Doing: "In progress"})
	}), 500, 180)
	settles(t, tt)
	if !tt.HasText("In progress") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTaskRowUnchecked(t *testing.T) {
	done := false
	tt := uitest.Open(t, padded(func() { TaskRow(testTask(), &done) }), 500, 180)
	settles(t, tt)
	if tt.HasText("check") {
		t.Errorf("unchecked row has checkmark: %q", tt.Texts())
	}
}

func TestBurndownRoadmapMotion(t *testing.T) {
	// 1.0 的入场动画只给「后插进已布局父件」的元素，装配那一轮是静止的，所以
	// 各自先空转一帧再显示出来，验进门时会动。
	for name, fn := range map[string]func(){
		"burndown": func() {
			Burndown([]BurndownPoint{{Day: "Mon", Remaining: 10, Ideal: 10}, {Day: "Tue", Remaining: 5, Ideal: 5}}, BurndownOptions{})
		},
		"roadmap": func() {
			Roadmap([]Quarter{{Label: "Q1", Items: []string{"UI refresh"}}}, RoadmapOptions{})
		},
	} {
		t.Run(name, func(t *testing.T) {
			show := ui.NewSignal(false)
			tt := uitest.Open(t, padded(func() { ui.Show(show, fn) }), 500, 250)
			tt.Frame()
			show.Set(true)
			tt.Frame()
			if !tt.FrameRequested() && !tt.Animating() {
				t.Errorf("%s has no motion", name)
			}
			// 要看的正是动画未停，不能走 settles，巡检断言补在收尾。
			quiet(t, tt)
		})
	}
}

func TestCopyOverrides(t *testing.T) {
	comments := []Comment{}
	draft := ""
	tt := uitest.Open(t, padded(func() {
		Comments(&comments, &draft, CommentsOptions{Author: "Reviewer"})
	}), 500, 300)
	settles(t, tt)
	click(t, tt, "Write a comment")
	tt.Type("Looks good")
	click(t, tt, "Send")
	if comments[0].Author != "Reviewer" {
		t.Errorf("author %q", comments[0].Author)
	}
	start := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 10)
	header := uitest.Open(t, padded(func() {
		SprintHeader("Sprint 1", start, end, SprintHeaderOptions{DateFormat: "2006-01-02"})
	}), 500, 180)
	if !header.HasText("2026-10-01") || !header.HasText("2026-10-11") {
		t.Errorf("date format %q", header.Texts())
	}
	// header 是后半段才建的 tester，但它记下的站点仍落在早先那个 tt 的水位之后，
	// 收尾只断言 tt 就能把两轮一起看着。
	quiet(t, tt)
}

func TestEstimateValidation(t *testing.T) {
	points := -3
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	ui.Render(func() { Estimate(&points, EstimateOptions{}) }, 500, 180, 1)
}

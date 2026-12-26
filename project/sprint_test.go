package project

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// panics wants a panic whose message holds want.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want %q", r, want)
		}
	}()
	ui.Render(view, 600, 500, 1)
}

// swapUnderPress presses name, reorders the data, then releases there.
func swapUnderPress(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("%q missing", name)
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	reorder()
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: y})
	tt.Frame()
}

func drag(tt *ui.Tester, from, to ui.Rect) {
	tt.Press(ui.Point{X: from.X + from.W/2, Y: from.Y + from.H/2}, 0)
	tt.MoveTo(ui.Point{X: to.X + to.W/2, Y: to.Y + to.H/2})
	tt.Release(ui.Point{X: to.X + to.W/2, Y: to.Y + to.H/2})
	tt.Frame()
}

func TestBoardDropsBeforeACard(t *testing.T) {
	lanes := []Lane{{Title: "To do", Cards: []Task{{ID: "a", Title: "Alpha"}}}, {Title: "Doing", Cards: []Task{{ID: "b", Title: "Beta"}}}}
	tt := uitest.Open(t, padded(func() { Board(&lanes, BoardOptions{}) }), 700, 500)
	settles(t, tt)
	a, _ := tt.Find("Alpha")
	b, _ := tt.Find("Beta")
	before := baseline()
	drag(tt, a, b)
	if len(lanes[0].Cards) != 0 || len(lanes[1].Cards) != 2 || lanes[1].Cards[0].ID != "a" {
		t.Errorf("lanes %v", lanes)
	}
	cues(t, before, sound.Drop)
	if !tt.HasText("Drop cards here") {
		t.Errorf("an empty lane shows no hint: %q", tt.Texts())
	}
}

func TestBoardChecks(t *testing.T) {
	lanes := []Lane{{Title: "To do", Cards: []Task{{ID: "a", Title: "A"}, {ID: "a", Title: "B"}}}}
	panics(t, `repeated "a"`, func() { Board(&lanes, BoardOptions{}) })
	lanes = []Lane{{Title: "To do"}, {Title: "To do"}}
	panics(t, `repeated "To do"`, func() { Board(&lanes, BoardOptions{}) })
	lanes = []Lane{{Title: "To do", Cards: []Task{{ID: "new-1", Title: "Taken"}}}}
	tt := uitest.Open(t, padded(func() { Board(&lanes, BoardOptions{}) }), 500, 400)
	settles(t, tt)
	click(t, tt, "Add card")
	if got := lanes[0].Cards[1].ID; got == "new-1" {
		t.Errorf("added card reused ID %q", got)
	}
}

func TestPickersKeepIdentityAcrossReorder(t *testing.T) {
	people := []string{"Maya Chen", "Kai Moreno"}
	selected := -1
	tt := uitest.Open(t, padded(func() { Assignee(people, &selected, AssigneeOptions{}) }), 500, 300)
	settles(t, tt)
	swapUnderPress(t, tt, "Maya Chen", func() { people[0], people[1] = people[1], people[0] })
	// 1.0 的行不随宿主换序而挪：按下去的是 Maya 那一行，松手仍算 Maya，
	// 落盘按名字找到它换位后的下标，而不是装配时的 0。
	if selected != 1 {
		t.Errorf("Assignee picked %d after a reorder", selected)
	}
	labels, on := []string{"Mobile", "Backend"}, []bool{false, false}
	tt = uitest.Open(t, padded(func() { Labels(labels, &on) }), 500, 200)
	settles(t, tt)
	swapUnderPress(t, tt, "Mobile", func() { labels[0], labels[1] = labels[1], labels[0] })
	if !on[1] || on[0] {
		t.Errorf("Labels toggled %v after a reorder, want the moved label", on)
	}
	items := []Subtask{{Title: "Cache"}, {Title: "Queue"}}
	tt = uitest.Open(t, padded(func() { Subtasks(&items, SubtasksOptions{}) }), 500, 300)
	settles(t, tt)
	swapUnderPress(t, tt, "Cache", func() { items[0], items[1] = items[1], items[0] })
	if !items[1].Done || items[0].Done {
		t.Errorf("Subtasks toggled %v after a reorder, want the moved item", items)
	}
}

func TestPickerChecks(t *testing.T) {
	selected := -1
	panics(t, `repeated "Ana"`, func() { Assignee([]string{"Ana", "Ana"}, &selected, AssigneeOptions{}) })
	points := 0
	panics(t, "option 3", func() { Estimate(&points, EstimateOptions{Points: []int{3, 3}}) })
	items := []Subtask{{Title: "A"}, {Title: "A"}}
	panics(t, `repeated "A"`, func() { Subtasks(&items, SubtasksOptions{}) })
}

func TestSprintHeaderStates(t *testing.T) {
	now := testerNow()
	midnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	far := time.Date(2500, 1, 1, 0, 0, 0, 0, time.UTC)
	today := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)
	cases := []struct {
		start, end time.Time
		want       string
	}{
		{now.Add(-9 * 24 * time.Hour), midnight.Add(-time.Second), "Ends today"},
		{now.Add(-9 * 24 * time.Hour), midnight.Add(time.Hour), "1 day left"},
		{now.Add(-10 * 24 * time.Hour), now.Add(-time.Hour), "Ended"},
		{now, far, fmt.Sprintf("%d days left", (far.Unix()-today.Unix())/86400)},
	}
	for _, tc := range cases {
		tt := uitest.Open(t, padded(func() { SprintHeader("Sprint 14", tc.start, tc.end, SprintHeaderOptions{}) }), 500, 260)
		tt.Frame()
		if !tt.HasText(tc.want) {
			t.Errorf("texts %q, want %q", tt.Texts(), tc.want)
		}
		// 四个区间的文案全部算于首轮，不等入场动画落定，巡检断言挂在每轮收尾。
		quiet(t, tt)
	}
}

func TestChartTotals(t *testing.T) {
	points := []BurndownPoint{{Day: "D1", Remaining: 10, Ideal: 10}, {Day: "D2", Remaining: 2.5, Ideal: 5}}
	tt := uitest.Open(t, padded(func() { Burndown(points, BurndownOptions{}) }), 500, 400)
	tt.Frame()
	if !tt.HasText("2.5 pts left") {
		t.Errorf("texts %q", tt.Texts())
	}
	sprints := []Sprint{{Name: "S1", Points: 30}, {Name: "S2", Points: 41}}
	vel := uitest.Open(t, padded(func() { Velocity(sprints, VelocityOptions{}) }), 500, 400)
	vel.Frame()
	if !vel.HasText("Avg 36 pts") {
		t.Errorf("texts %q", vel.Texts())
	}
	// 两张图都只画一帧就对数，收尾对先建的 tt 巡检一次：报告按建立水位截切片，
	// vel 之后记下的站点同样落在 tt 那一段里。
	quiet(t, tt)
}

func TestTimelineKeepsIdentityAcrossReorder(t *testing.T) {
	tasks := []TimelineTask{{Title: "Research", Start: 0, End: 0.2}, {Title: "Design", Start: 0.2, End: 0.4}}
	tt := uitest.Open(t, padded(func() { Timeline(&tasks, TimelineOptions{}) }), 700, 300)
	settles(t, tt)
	r, _ := tt.Find("Research")
	x, y := r.X+r.W+50, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tasks[0], tasks[1] = tasks[1], tasks[0]
	tt.Frame()
	tt.MoveTo(ui.Point{X: x + 100, Y: y})
	tt.Release(ui.Point{X: x + 100, Y: y})
	tt.Frame()
	if tasks[0].End != 0.4 || tasks[1].End <= 0.2 {
		t.Errorf("drag resized the wrong task: %v", tasks)
	}
	panics(t, `repeated "Beta"`, func() {
		dup := []TimelineTask{{Title: "Beta", Start: 0, End: 0.5}, {Title: "Beta", Start: 0.5, End: 1}}
		Timeline(&dup, TimelineOptions{})
	})
}

func TestRoadmapAndMilestone(t *testing.T) {
	quarters := []Quarter{{Label: "Q3", Items: []string{"Trips"}}, {Label: "Q4", Items: []string{"Sync"}}}
	tt := uitest.Open(t, padded(func() { Roadmap(quarters, RoadmapOptions{Current: "Q4"}) }), 600, 300)
	settles(t, tt)
	if !tt.HasText("Now") {
		t.Errorf("texts %q", tt.Texts())
	}
	tt = uitest.Open(t, padded(func() { Milestone("Beta", "Nov 12", 0.999, MilestoneOptions{}) }), 500, 200)
	settles(t, tt)
	if !tt.HasText("99%") || tt.HasText("Reached") {
		t.Errorf("texts %q", tt.Texts())
	}
	tt = uitest.Open(t, padded(func() { Milestone("Beta", "Nov 12", 1, MilestoneOptions{}) }), 500, 200)
	settles(t, tt)
	if !tt.HasText("Reached") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestIssueParts(t *testing.T) {
	bad := Issue{Key: "A-1", Title: "Crash", Type: "Bug", Points: -1}
	panics(t, `invalid issue "A-1"`, func() { IssueCard(bad, IssueCardOptions{}) })
	action := IssueNone
	issue := Issue{Key: "A-1", Title: "Crash", Type: "Bug", Priority: Urgent}
	tt := uitest.Open(t, padded(func() { IssueHeader(issue, Doing, &action, IssueHeaderOptions{}) }), 600, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Edit")
	if action != IssueEdit || !tt.HasText("Urgent") || !tt.HasText("Doing") {
		t.Errorf("action %v texts %q", action, tt.Texts())
	}
	cues(t, before, sound.Tap)
}

func TestCommentsEmptyAndEnter(t *testing.T) {
	comments, draft := []Comment{}, ""
	tt := uitest.Open(t, padded(func() { Comments(&comments, &draft, CommentsOptions{}) }), 500, 400)
	settles(t, tt)
	if !tt.HasText("No comments yet") {
		t.Errorf("texts %q", tt.Texts())
	}
	click(t, tt, "Write a comment")
	tt.Type("Ship it")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if len(comments) != 1 || comments[0].Text != "Ship it" || tt.HasText("No comments yet") {
		t.Errorf("comments %v texts %q", comments, tt.Texts())
	}
}

func TestTimeTrackerShowsLiveTotal(t *testing.T) {
	running, total := false, 2*time.Hour+14*time.Minute+9*time.Second
	tt := uitest.Open(t, padded(func() { TimeTracker(&running, &total, TimeTrackerOptions{}) }), 500, 200)
	settles(t, tt)
	click(t, tt, "Start")
	tt.Advance(65 * time.Second)
	if !tt.HasText("2:15:14") || !tt.HasText("Running") {
		t.Errorf("texts %q", tt.Texts())
	}
	big := time.Duration(math.MaxInt64 - int64(time.Second))
	running = true
	over := uitest.Open(t, padded(func() { TimeTracker(&running, &big, TimeTrackerOptions{}) }), 500, 200)
	over.Advance(3 * time.Second)
	if over.HasText("-") {
		t.Errorf("clock wrapped: %q", over.Texts())
	}
	// 第二个 tester 若不重命名，先建那个 tt 就被顶掉了，没人再看第一段（settles 之后的
	// 重绘）；留着 tt 在收尾巡检一次，两轮一起看着。
	quiet(t, tt)
}

func TestBacklogChecks(t *testing.T) {
	issues := []Issue{{Key: "A-1", Title: "One", Type: "Task", Points: math.MaxInt}, {Key: "A-2", Title: "Two", Type: "Task", Points: 1}}
	panics(t, "points overflow", func() { Backlog(&issues, BacklogOptions{}) })
	issues = []Issue{{Key: "A-1", Title: "One", Type: "Task"}, {Key: "A-1", Title: "Two", Type: "Task"}}
	panics(t, `repeated "A-1"`, func() { Backlog(&issues, BacklogOptions{}) })
	issues = []Issue{{Key: "A-1", Title: "One", Type: "Task", Points: 3}, {Key: "A-2", Title: "Two", Type: "Bug", Points: 5}}
	tt := uitest.Open(t, padded(func() { Backlog(&issues, BacklogOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("2 issues · 8 pts") {
		t.Errorf("texts %q", tt.Texts())
	}
}

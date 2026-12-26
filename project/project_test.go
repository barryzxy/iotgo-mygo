package project

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestBoard(t *testing.T) {
	lanes := []Lane{{Title: "Todo", Cards: []Task{{ID: "t1", Title: "Task"}}}, {Title: "Doing"}}
	tt := uitest.Open(t, padded(func() { Board(&lanes, BoardOptions{}) }), 700, 400)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Add card")
	if len(lanes[0].Cards) != 2 {
		t.Errorf("cards %v", lanes[0].Cards)
	}
	r, _ := tt.Find("Task")
	zone, _ := tt.Find("Doing")
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: zone.X + zone.W/2, Y: zone.Y + zone.H + 20})
	tt.Release(ui.Point{X: zone.X + zone.W/2, Y: zone.Y + zone.H + 20})
	tt.Frame()
	if len(lanes[0].Cards) != 1 || len(lanes[1].Cards) != 1 || lanes[1].Cards[0].ID != "t1" {
		t.Errorf("lanes %v", lanes)
	}
	cues(t, before, sound.Pop, sound.Drop)
}

func TestTaskCard(t *testing.T) {
	tt := uitest.Open(t, padded(func() { TaskCard(testTask()) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("Ship UI") || !tt.HasText("Friday") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTaskRow(t *testing.T) {
	done := false
	tt := uitest.Open(t, padded(func() { TaskRow(testTask(), &done) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Ship UI")
	if !done {
		t.Error("task not checked")
	}
	cues(t, before, sound.Toggle)
}

// 点了勾选，这一行才认得自己变了。*done 原先没镜像，样式与勾形读的都是装配那一眼的
// 值，翻了也像没翻；宿主绕过点击自己改 *done（批量归档）时同样不该掉下。
func TestTaskRowCheckFollowsHost(t *testing.T) {
	th := ui.LightTheme()
	done := false
	tt := uitest.Open(t, padded(func() { TaskRow(testTask(), &done) }), 500, 180)
	settles(t, tt)
	r, ok := tt.Find("Ship UI")
	if !ok {
		t.Fatal("找不到勾选圆那一颗")
	}
	// 格子里涂了多少 Success：没勾上该是 0，勾上该是一小片。样式读数里没有信号的话，
	// 这一片永远涂不上去。
	lit := func() int {
		n := 0
		for x := int(r.X) + 2; x < int(r.X+r.W)-2; x++ {
			for y := int(r.Y) + 2; y < int(r.Y+r.H)-2; y++ {
				if p := tt.Image().RGBAAt(x, y); p.R == th.Success.R && p.G == th.Success.G && p.B == th.Success.B {
					n++
				}
			}
		}
		return n
	}
	if lit() != 0 || tt.Checked("Ship UI") {
		t.Fatalf("未勾选就有成功色或已选态: lit %d, checked %v", lit(), tt.Checked("Ship UI"))
	}
	click(t, tt, "Ship UI")
	tt.Advance(time.Second)
	if !tt.Checked("Ship UI") || lit() == 0 {
		t.Errorf("勾选后 checked=%v, 成功色像素 %d", tt.Checked("Ship UI"), lit())
	}
	done = false
	tt.Advance(time.Second)
	if tt.Checked("Ship UI") || lit() != 0 {
		t.Errorf("宿主把 *done 改回去了，这一行还停在勾选态：checked=%v, 成功色 %d", tt.Checked("Ship UI"), lit())
	}
	quiet(t, tt)
}

func TestSubtasks(t *testing.T) {
	items := []Subtask{{Title: "One"}}
	tt := uitest.Open(t, padded(func() { Subtasks(&items, SubtasksOptions{}) }), 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "One")
	if !items[0].Done || !tt.HasText("1 of 1") {
		t.Errorf("items %v texts %q", items, tt.Texts())
	}
	cues(t, before, sound.Toggle)
}

func TestPriority(t *testing.T) {
	level := Medium
	tt := uitest.Open(t, padded(func() { Priority(&level, PriorityOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Urgent")
	if level != Urgent {
		t.Errorf("level %v", level)
	}
	cues(t, before, sound.Select)
}

func TestStatus(t *testing.T) {
	status := Todo
	tt := uitest.Open(t, padded(func() { Status(&status, StatusOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Done")
	if status != Done {
		t.Errorf("status %v", status)
	}
	cues(t, before, sound.Select)
}

func TestAssignee(t *testing.T) {
	selected := -1
	tt := uitest.Open(t, padded(func() { Assignee([]string{"Ana Lima", "Kai Moreno"}, &selected, AssigneeOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Kai Moreno")
	if selected != 1 {
		t.Errorf("selected %d", selected)
	}
	cues(t, before, sound.Select)
	// 宿主把选中位次清掉，卡头那颗 chip 得回到无人：单向桥下它还指着 Kai Moreno。
	selected = -1
	park(tt)
	if !tt.HasText("Unassigned") {
		t.Errorf("宿主清空后 texts %q", tt.Texts())
	}
}

func TestLabels(t *testing.T) {
	selected := []bool{false}
	tt := uitest.Open(t, padded(func() { Labels([]string{"UI"}, &selected) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "UI")
	if !selected[0] {
		t.Errorf("selected %v", selected)
	}
	cues(t, before, sound.Toggle)
}

func TestEstimate(t *testing.T) {
	points := 3
	tt := uitest.Open(t, padded(func() { Estimate(&points, EstimateOptions{}) }), 500, 180)
	settles(t, tt)
	// 选中态得念着 *points：把 on 定在装配那一轮时，首轮亮的是 3，点完还是 3。
	if !tt.Checked("3") || tt.Checked("5") {
		t.Fatalf("装配首轮: three=%v five=%v", tt.Checked("3"), tt.Checked("5"))
	}
	if !tt.HasText("3 pts") {
		t.Errorf("首轮 chip 文案 %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "5")
	if points != 5 {
		t.Errorf("points %d", points)
	}
	tt.Advance(time.Second)
	if !tt.Checked("5") || tt.Checked("3") {
		t.Errorf("点了 5 之后: five=%v three=%v", tt.Checked("5"), tt.Checked("3"))
	}
	if !tt.HasText("5 pts") || tt.HasText("3 pts") {
		t.Errorf("点选后 chip 文案 %q", tt.Texts())
	}
	cues(t, before, sound.Select)
	// 宿主在别处改了点数，chip 文案与两颗 Checked 得跟着换：单向桥下它们还指着 5。
	points = 8
	park(tt)
	if !tt.Checked("8") || tt.Checked("5") || !tt.HasText("8 pts") {
		t.Errorf("宿主改点后: eight=%v five=%v texts %q", tt.Checked("8"), tt.Checked("5"), tt.Texts())
	}
}

func TestSprintHeader(t *testing.T) {
	start := testerNow()
	end := start.AddDate(0, 0, 10)
	tt := uitest.Open(t, padded(func() { SprintHeader("Sprint 1", start, end, SprintHeaderOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Sprint 1") || !tt.HasText("10 days left") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestBurndown(t *testing.T) {
	points := []BurndownPoint{{Day: "Mon", Remaining: 10, Ideal: 10}, {Day: "Tue", Remaining: 5, Ideal: 5}}
	tt := uitest.Open(t, padded(func() { Burndown(points, BurndownOptions{}) }), 500, 250)
	settles(t, tt)
}

func TestVelocity(t *testing.T) {
	sprints := []Sprint{{Name: "S1", Points: 20}}
	tt := uitest.Open(t, padded(func() { Velocity(sprints, VelocityOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("S1") || !tt.HasText("20") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTimeline(t *testing.T) {
	tasks := []TimelineTask{{Title: "Task", Start: 0.1, End: 0.5}}
	tt := uitest.Open(t, padded(func() { Timeline(&tasks, TimelineOptions{}) }), 700, 220)
	settles(t, tt)
	r, _ := tt.Find("Task")
	before := baseline()
	x, y := r.X+r.W+50, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 100, Y: y})
	tt.Release(ui.Point{X: x + 100, Y: y})
	tt.Frame()
	if tasks[0].End <= 0.5 {
		t.Errorf("end %v", tasks[0].End)
	}
	cues(t, before, sound.Tick)
}

func TestRoadmap(t *testing.T) {
	quarters := []Quarter{{Label: "Q1", Items: []string{"UI refresh"}}}
	tt := uitest.Open(t, padded(func() { Roadmap(quarters, RoadmapOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("Q1") || !tt.HasText("UI refresh") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestMilestone(t *testing.T) {
	tt := uitest.Open(t, padded(func() { Milestone("Launch", "Nov 1", 0.5, MilestoneOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Launch") || !tt.HasText("Due Nov 1") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestIssueCard(t *testing.T) {
	issue := Issue{Key: "UI-1", Title: "Ship UI", Type: "Story", Priority: High}
	tt := uitest.Open(t, padded(func() { IssueCard(issue, IssueCardOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("UI-1") || !tt.HasText("Story") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestIssueHeader(t *testing.T) {
	action := IssueNone
	issue := Issue{Key: "UI-1", Title: "Ship UI", Type: "Story", Priority: High}
	tt := uitest.Open(t, padded(func() { IssueHeader(issue, Todo, &action, IssueHeaderOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Close")
	if action != IssueClose {
		t.Errorf("action %v", action)
	}
	cues(t, before, sound.Tap)
}

func TestComments(t *testing.T) {
	comments := []Comment{}
	draft := ""
	tt := uitest.Open(t, padded(func() {
		Comments(&comments, &draft, CommentsOptions{})
	}), 500, 300)
	settles(t, tt)
	click(t, tt, "Write a comment")
	tt.Type("Looks good")
	before := baseline()
	click(t, tt, "Send")
	if len(comments) != 1 || draft != "" {
		t.Errorf("comments %v draft %q", comments, draft)
	}
	cues(t, before, sound.Send)
	// 宿主在输入框外写了草稿，发送那颗得从禁用里回来：单向桥下信号还是空的。
	draft = "External note"
	park(tt)
	if err := tt.Click("Send"); err == nil {
		tt.Frame()
	}
	tt.Advance(time.Second)
	if len(comments) != 2 || comments[1].Text != "External note" {
		t.Errorf("宿主写草稿后 comments %v", comments)
	}
}

func TestTimeTracker(t *testing.T) {
	running, total := false, time.Duration(0)
	tt := uitest.Open(t, padded(func() { TimeTracker(&running, &total, TimeTrackerOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Start")
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Stop")
	if running || total <= 0 {
		t.Errorf("running %v total %v", running, total)
	}
	cues(t, before, sound.Toggle, sound.Toggle)
}

func TestBacklog(t *testing.T) {
	issues := []Issue{{Key: "A-1", Title: "Alpha", Type: "Task"}, {Key: "A-2", Title: "Beta", Type: "Bug"}}
	tt := uitest.Open(t, padded(func() { Backlog(&issues, BacklogOptions{}) }), 500, 300)
	settles(t, tt)
	a, _ := tt.Find("Alpha")
	b, _ := tt.Find("Beta")
	before := baseline()
	tt.Press(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0)
	tt.MoveTo(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	tt.Release(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	tt.Frame()
	if issues[0].Title != "Beta" {
		t.Errorf("issues %v", issues)
	}
	cues(t, before, sound.Drop)
}

package project

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestEpic(t *testing.T) {
	children := []Task{{ID: "a", Title: "A", Done: true}, {ID: "b", Title: "B"}}
	tt := uitest.Open(t, padded(func() { Epic("Epic", children, EpicOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("1 of 2 done") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestDependencies(t *testing.T) {
	opened := ""
	tt := uitest.Open(t, padded(func() {
		Dependencies([]Link{{Key: "ATL-1", Title: "Auth"}}, []Link{{Key: "ATL-2", Title: "Billing"}}, &opened, DependenciesOptions{})
	}), 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "ATL-1")
	if opened != "ATL-1" {
		t.Errorf("opened %q", opened)
	}
	cues(t, before, sound.Open)
}

func TestWatchers(t *testing.T) {
	watching := false
	tt := uitest.Open(t, padded(func() { Watchers([]string{"Ana"}, &watching, WatchersOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Watch")
	if !watching {
		t.Error("not watching")
	}
	cues(t, before, sound.Toggle)
	// 宿主把 watching 拨回去，按钮脸得自己收回来：单向桥下它停在 Watching。
	watching = false
	park(tt)
	if !tt.HasExactText("Watch") || tt.HasExactText("Watching") {
		t.Errorf("宿主拨回后 texts %q", tt.Texts())
	}
}

func TestWorkload(t *testing.T) {
	people := []WorkloadPerson{{Name: "Ana", Load: 0.8}}
	tt := uitest.Open(t, padded(func() { Workload(people, WorkloadOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Ana") || !tt.HasText("80%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestProjectCard(t *testing.T) {
	tt := uitest.Open(t, padded(func() { ProjectCard("iotgo-mygo", []string{"Ana"}, 0.5, ProjectCardOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("iotgo-mygo") || !tt.HasText("1 member") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestProjectHeader(t *testing.T) {
	tab := "Tasks"
	tt := uitest.Open(t, padded(func() {
		ProjectHeader("iotgo-mygo", &tab, []string{"Tasks", "Docs"}, ProjectHeaderOptions{})
	}), 500, 220)
	settles(t, tt)
	// 高亮得跟着 *tab 走：把 on 定在装配那一轮时，点了 Docs 而下划线与 Checked 还在 Tasks 上。
	if !tt.Checked("Tasks") || tt.Checked("Docs") {
		t.Fatalf("装配首轮: tasks=%v docs=%v", tt.Checked("Tasks"), tt.Checked("Docs"))
	}
	before := baseline()
	click(t, tt, "Docs")
	if tab != "Docs" {
		t.Errorf("tab %q", tab)
	}
	tt.Advance(time.Second)
	if !tt.Checked("Docs") || tt.Checked("Tasks") {
		t.Errorf("切页后: docs=%v tasks=%v", tt.Checked("Docs"), tt.Checked("Tasks"))
	}
	cues(t, before, sound.Select)
	// 宿主在别处改了 tab，下划线与 Checked 得跟着换：单向桥下它们还指着 Docs。
	tab = "Tasks"
	park(tt)
	if !tt.Checked("Tasks") || tt.Checked("Docs") {
		t.Errorf("宿主改页后: tasks=%v docs=%v", tt.Checked("Tasks"), tt.Checked("Docs"))
	}
}

func TestChecklist(t *testing.T) {
	items := []ChecklistItem{{ID: "a", Title: "One"}}
	tt := uitest.Open(t, padded(func() { Checklist(&items, ChecklistOptions{}) }), 500, 250)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Toggle One")
	click(t, tt, "Add item")
	if !items[0].Done || len(items) != 2 {
		t.Errorf("items %v", items)
	}
	cues(t, before, sound.Toggle, sound.Pop)
}

func TestRetro(t *testing.T) {
	columns := []RetroColumn{{Title: "Went well"}}
	tt := uitest.Open(t, padded(func() { Retro(&columns, RetroOptions{}) }), 500, 250)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Add card")
	if len(columns[0].Cards) != 1 {
		t.Errorf("cards %v", columns[0].Cards)
	}
	cues(t, before, sound.Pop)
}

func TestVote(t *testing.T) {
	votes := []int{0}
	tt := uitest.Open(t, padded(func() { Vote([]string{"Idea"}, &votes, VoteOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Vote for Idea")
	if votes[0] != 1 {
		t.Errorf("votes %v", votes)
	}
	cues(t, before, sound.Pop)
}

func TestStandUp(t *testing.T) {
	people := []StandUpPerson{{Name: "Ana", Yesterday: "Review", Today: "Build", Blockers: "None"}}
	tt := uitest.Open(t, padded(func() { StandUp(people, StandUpOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("Ana") || !tt.HasText("Build") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestDocCard(t *testing.T) {
	tt := uitest.Open(t, padded(func() { DocCard("Spec", "2m ago", DocCardOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Spec") || !tt.HasText("Edited 2m ago") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestWhiteboard(t *testing.T) {
	notes := []StickyNote{{ID: "n1", Text: "Idea", X: 0.1, Y: 0.1}}
	tt := uitest.Open(t, padded(func() { Whiteboard(&notes) }), 600, 400)
	settles(t, tt)
	r, _ := tt.Find("Idea")
	before := baseline()
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	t.Logf("rect %v focused %v", r, tt.Focused("Idea"))
	tt.MoveTo(ui.Point{X: x + 40, Y: y + 20})
	tt.Release(ui.Point{X: x + 40, Y: y + 20})
	tt.Frame()
	if notes[0].X <= 0.1 || notes[0].Y <= 0.1 {
		t.Errorf("note did not move: %+v", notes[0])
	}
	cues(t, before, sound.Drop)
}

func TestMindMap(t *testing.T) {
	added := -1
	tt := uitest.Open(t, padded(func() { MindMap("Center", []string{"Branch"}, &added, MindMapOptions{}) }), 500, 450)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Add branch")
	if added != 1 {
		t.Errorf("added %d", added)
	}
	cues(t, before, sound.Pop)
}

func TestOKR(t *testing.T) {
	results := []KeyResult{{Title: "Grow", Current: 50, Target: 100}}
	tt := uitest.Open(t, padded(func() { OKR("Objective", results, OKROptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("Objective") || !tt.HasText("50/100") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestRisks(t *testing.T) {
	risks := []Risk{{Title: "Delay", Likelihood: 2, Impact: 3}}
	tt := uitest.Open(t, padded(func() { Risks(risks, RisksOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Delay") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestChanges(t *testing.T) {
	entries := []Change{{Text: "Updated", Time: "10:00"}}
	tt := uitest.Open(t, padded(func() { Changes(entries, ChangesOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Updated") || !tt.HasText("10:00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestRelease(t *testing.T) {
	shipped := false
	tt := uitest.Open(t, padded(func() { Release("v1.0", []ReleaseItem{{Text: "Feature"}}, &shipped, ReleaseOptions{}) }), 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Ship")
	if !shipped {
		t.Error("release not shipped")
	}
	cues(t, before, sound.Success)
	// 宿主撤回 shipped，章与按钮脸两处都得换回来：单向桥下它们一起停在 Shipped。
	shipped = false
	park(tt)
	if !tt.HasExactText("Draft") || tt.HasExactText("Shipped") {
		t.Errorf("宿主撤回后 texts %q", tt.Texts())
	}
}

func TestTeamLoad(t *testing.T) {
	weeks := []TeamWeek{{Person: "Ana", Loads: []float64{0.5, 0.6, 0.7, 0.8}}}
	tt := uitest.Open(t, padded(func() { TeamLoad(weeks, TeamLoadOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("Ana") || !tt.HasText("80%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTemplates(t *testing.T) {
	selected := -1
	templates := []Template{{Title: "Kanban", Description: "Board"}}
	tt := uitest.Open(t, padded(func() { Templates(templates, &selected) }), 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Kanban")
	if selected != 0 {
		t.Errorf("selected %d", selected)
	}
	cues(t, before, sound.Select)
}

func TestQuickAdd(t *testing.T) {
	title, created := "tomorrow", false
	var due time.Time
	tt := uitest.Open(t, padded(func() {
		QuickAdd(&title, &due, &created, QuickAddOptions{})
	}), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Add")
	if !created || due.IsZero() || due.Day() != testerNow().AddDate(0, 0, 1).Day() {
		t.Errorf("created %v due %v", created, due)
	}
	cues(t, before, sound.Pop)
}

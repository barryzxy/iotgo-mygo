package project

import (
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestWhiteboardStoredPositions(t *testing.T) {
	notes := []StickyNote{{ID: "a", Text: "A", X: 0.6, Y: 0.2}, {ID: "b", Text: "B", X: 0.2, Y: 0.6}}
	tt := uitest.Open(t, padded(func() { Whiteboard(&notes) }), 600, 400)
	settles(t, tt)
	r, _ := tt.Find("A")
	if r.X < 200 {
		t.Errorf("stored X ignored: %v", r)
	}
	before := baseline()
	b, _ := tt.Find("B")
	x, y := b.X+b.W/2, b.Y+b.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 40, Y: y + 20})
	tt.Release(ui.Point{X: x + 40, Y: y + 20})
	tt.Frame()
	if notes[0].X != 0.6 || notes[0].Y != 0.2 || notes[1].X <= 0.2 || notes[1].Y <= 0.6 {
		t.Errorf("notes committed incorrectly: %+v", notes)
	}
	cues(t, before, sound.Drop)
}

func TestEpicCompletion(t *testing.T) {
	children := []Task{{ID: "a", Title: "A", Done: true}, {ID: "b", Title: "B"}}
	tt := uitest.Open(t, padded(func() { Epic("Epic", children, EpicOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("1 of 2 done") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestChecklistEdit(t *testing.T) {
	items := []ChecklistItem{{ID: "a", Title: "Old", Done: true}}
	tt := uitest.Open(t, padded(func() { Checklist(&items, ChecklistOptions{}) }), 500, 220)
	settles(t, tt)
	r, _ := tt.Find("Old")
	// 1.0 的 EditableText 只在双击（Clicks 2）或回车时进入编辑，两次单点不算。
	at := ui.Point{X: r.X + 5, Y: r.Y + 5}
	tt.PressButton(at, 0, 2)
	tt.ReleaseButton(at, 0)
	tt.Type("New")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if items[0].Title != "New" {
		t.Errorf("title %q", items[0].Title)
	}
}

func TestRisksPosition(t *testing.T) {
	// 1.0 的视图只装配一轮，宿主改切片后得重搭一个才看得出挪了格：这里验的是
	// 格子位置确实由 Likelihood × Impact 算出来，而不是钉在某一格上。
	at := func(likelihood, impact int) ui.Rect {
		risks := []Risk{{Title: "Delay", Likelihood: likelihood, Impact: impact}}
		tt := uitest.Open(t, padded(func() { Risks(risks, RisksOptions{}) }), 500, 400)
		settles(t, tt)
		r, _ := tt.Find("Delay")
		return r
	}
	first, second := at(1, 5), at(5, 1)
	if first.X == second.X || first.Y == second.Y {
		t.Errorf("risk did not move: %v %v", first, second)
	}
}

func TestQuickAddSuffix(t *testing.T) {
	title, created := "Ship UI tomorrow", false
	var due time.Time
	tt := uitest.Open(t, padded(func() {
		QuickAdd(&title, &due, &created, QuickAddOptions{})
	}), 500, 180)
	settles(t, tt)
	click(t, tt, "Add")
	if !created || due.IsZero() {
		t.Errorf("created %v due %v", created, due)
	}
}

func TestVoteNegative(t *testing.T) {
	votes := []int{-1}
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	ui.Render(func() { Vote([]string{"Idea"}, &votes, VoteOptions{}) }, 500, 180, 1)
}

func TestStaticMotion(t *testing.T) {
	// 1.0 的入场动画只给「后插进已布局父件」的元素：窗口第一帧 stats.Frames
	// 仍是 0，装配那一轮直接静止（见 ui/transition.go 的 enters）。所以先立一个
	// 空壳、空转一帧，再把组件显示出来，验它进门时会动。
	for name, fn := range map[string]func(){
		"dependencies": func() {
			opened := ""
			Dependencies([]Link{{Key: "ATL-1", Title: "Auth"}}, nil, &opened, DependenciesOptions{})
		},
		"standup": func() {
			StandUp([]StandUpPerson{{Name: "Ana", Yesterday: "A", Today: "B"}}, StandUpOptions{})
		},
		"risks":   func() { Risks([]Risk{{Title: "Delay", Likelihood: 2, Impact: 3}}, RisksOptions{}) },
		"changes": func() { Changes([]Change{{Text: "Updated", Time: "now"}}, ChangesOptions{}) },
		"teamload": func() {
			TeamLoad([]TeamWeek{{Person: "Ana", Loads: []float64{0.5, 0.5, 0.5, 0.5}}}, TeamLoadOptions{})
		},
	} {
		t.Run(name, func(t *testing.T) {
			show := ui.NewSignal(false)
			tt := uitest.Open(t, padded(func() { ui.Show(show, fn) }), 500, 250)
			tt.Frame()
			show.Set(true)
			tt.Frame()
			if !tt.FrameRequested() && !tt.Animating() {
				t.Error("no arrival motion")
			}
			// 这条测的就是「还在动」，套不上 settles，巡检断言补在收尾。
			quiet(t, tt)
		})
	}
}

func TestWhiteboardOversizedNote(t *testing.T) {
	notes := []StickyNote{{ID: "a", Text: strings.Repeat("long ", 200), X: 1, Y: 1}}
	tt := uitest.Open(t, func() { Whiteboard(&notes) }, 100, 80)
	settles(t, tt)
	if notes[0].X < 0 || notes[0].Y < 0 || notes[0].X > 1 || notes[0].Y > 1 {
		t.Errorf("invalid position: %+v", notes[0])
	}
}

func TestWhiteboardInsertedNoteSettles(t *testing.T) {
	// 1.0 的视图只装配一轮：往宿主切片里追加一条、或者把一条改长，都得重搭一个
	// 才画得出来。这里验的是新便签进门后仍按自己的尺寸夹进画布，而不是钉在
	// 装配那一刻的零号盒子上。
	notes := []StickyNote{{ID: "a", Text: "A", X: 0, Y: 0}, {ID: "b", Text: "B", X: 1, Y: 1}}
	tt := uitest.Open(t, padded(func() { Whiteboard(&notes) }), 600, 400)
	settles(t, tt)
	r, ok := tt.Find("B")
	if !ok || r.X+r.W > 600 || r.Y+r.H > 400 {
		t.Errorf("inserted note clipped: %v found %v notes %+v texts %q", r, ok, notes, tt.Texts())
	}
	notes[1].Text = strings.Repeat("long ", 40)
	tt = uitest.Open(t, padded(func() { Whiteboard(&notes) }), 600, 400)
	settles(t, tt)
	r, ok = tt.Find(notes[1].Text)
	if !ok || r.Y+r.H > 400 {
		t.Errorf("grown note clipped: %v found %v", r, ok)
	}
}

func TestWhiteboardCanvasShrink(t *testing.T) {
	notes := []StickyNote{{ID: "a", Text: "A", X: 0.6, Y: 0.2}}
	tt := uitest.Open(t, padded(func() { Whiteboard(&notes) }), 600, 400)
	settles(t, tt)
	tt.Resize(200, 400)
	settles(t, tt)
	r, ok := tt.Find("A")
	if !ok || r.X+r.W > 200 {
		t.Errorf("note lost after shrink: %v found %v", r, ok)
	}
}

func TestMindMapRequestsNewBranch(t *testing.T) {
	added := -1
	tt := uitest.Open(t, padded(func() {
		MindMap("Center", []string{"Branch"}, &added, MindMapOptions{})
	}), 500, 450)
	settles(t, tt)
	click(t, tt, "Add branch")
	if added != 1 {
		t.Errorf("added index %d, want 1", added)
	}
}

func TestQuickAddDateUsesClockLocation(t *testing.T) {
	now := time.Date(2026, 10, 23, 9, 0, 0, 0, time.FixedZone("New York", -4*3600))
	due := parseQuickDue(now, "Ship 2026-10-24")
	if due.Location() != now.Location() || due.YearDay() != 297 || due.Hour() != 0 {
		t.Errorf("due %v in %v", due, due.Location())
	}
}

func TestOKRFractionalValues(t *testing.T) {
	results := []KeyResult{{Title: "Grow", Current: 0.1, Target: 0.2}}
	tt := uitest.Open(t, padded(func() { OKR("Objective", results, OKROptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("0.1/0.2") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestC50CopyOverrides(t *testing.T) {
	children := []Task{{ID: "a", Title: "A", Done: true}, {ID: "b", Title: "B"}}
	tt := uitest.Open(t, padded(func() { Epic("Epic", children, EpicOptions{Done: "%d/%d complete"}) }), 500, 220)
	if !tt.HasText("1/2 complete") {
		t.Errorf("texts %q", tt.Texts())
	}
	card := uitest.Open(t, padded(func() {
		ProjectCard("iotgo-mygo", []string{"Ana", "Ben"}, 0.5, ProjectCardOptions{Members: "%d people"})
	}), 500, 220)
	if !card.HasText("2 people") {
		t.Errorf("texts %q", card.Texts())
	}
	people := []StandUpPerson{{Name: "Ana", Yesterday: "A", Today: "B", Blockers: "C"}}
	stand := uitest.Open(t, padded(func() { StandUp(people, StandUpOptions{Yesterday: "Y", Today: "T", Blockers: "B"}) }), 500, 220)
	if !stand.HasText("Y") || !stand.HasText("T") || !stand.HasText("C") || stand.HasText("Yesterday") {
		t.Errorf("texts %q", stand.Texts())
	}
	// 三个 tester 都只看首轮文案、不等动画，收尾对最早那个 tt 巡检一次即可：
	// 报告是全局切片按 tester 建立时的水位截的，card 与 stand 记下的站点也在这一段里。
	quiet(t, tt)
}

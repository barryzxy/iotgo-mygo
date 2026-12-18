package agent

import (
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestProposedDiff(t *testing.T) {
	diff := "@@ -1,3 +1,3 @@\n # Launch\n-Ship in June\n+Ship in July\n+Add pricing slide\n"
	for _, tc := range []struct {
		button, shown string
		want          Decision
		cue           sound.Cue
	}{{"Apply", "Applied", Allowed, sound.Success}, {"Reject", "Rejected", Denied, sound.Close}} {
		decision, changed := Undecided, 0
		tt := ui.NewTester(padded(func() {
			root, _, _ := ProposedDiff("docs/deck.md", diff, &decision, ProposedDiffOptions{})
			root.OnChange(func() { changed++ })
		}), 600, 400)
		settles(t, tt, "diff")
		if !tt.HasText("+2") || !tt.HasText("−1") || !tt.HasText("Ship in July") {
			t.Fatalf("texts %q", tt.Texts())
		}
		before := baseline()
		click(t, tt, tc.button)
		settles(t, tt, "decided diff")
		if decision != tc.want || changed != 1 || !tt.HasText(tc.shown) || tt.Click("Apply") == nil {
			t.Errorf("%s: decision %d changed %d texts %q", tc.button, decision, changed, tt.Texts())
		}
		cues(t, before, tc.cue)
	}
	panics(t, "nil decision", func() { render(func() { ProposedDiff("a", "+b", nil, ProposedDiffOptions{}) }) })
}

func TestEvalScore(t *testing.T) {
	checks := []EvalCheck{{Name: "Accuracy", Score: 0.92, Pass: 0.8}, {Name: "Tone", Score: 0.55, Pass: 0.7}}
	tt := ui.NewTester(padded(func() { EvalScore("Evals", checks, EvalScoreOptions{}) }), 500, 300)
	settles(t, tt, "evals")
	for _, s := range []string{"1 of 2 passed", "0.92", "0.55"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
	panics(t, "over one", func() {
		render(func() { EvalScore("E", []EvalCheck{{Name: "x", Score: 2}}, EvalScoreOptions{}) })
	})
}

func TestRateAnswer(t *testing.T) {
	rating, reason, sent, sends := 0, -1, false, 0
	reasons := []string{"Inaccurate", "Too long"}
	tt := ui.NewTester(padded(func() {
		_, send := RateAnswer(&rating, reasons, &reason, &sent, RateAnswerOptions{})
		send.OnClick(func() { sends++ })
	}), 500, 300)
	settles(t, tt, "rate")
	if tt.HasText("Too long") {
		t.Fatal("reasons shown before a rating")
	}
	before := baseline()
	click(t, tt, "Not helpful")
	settles(t, tt, "reasons")
	// 两颗拇指的勾选与墨色都得跟着 *rating 现问：岛会重建，但补间目标只在创建那一轮算一次，
	// 读裸指针的话巡检会把它们报成 never run again。
	wantChecked(t, tt, "Not helpful", true)
	wantChecked(t, tt, "Helpful", false)
	click(t, tt, "Send feedback")
	if sent {
		t.Fatal("sent without a reason")
	}
	click(t, tt, "Too long")
	wantChecked(t, tt, "Too long", true)
	click(t, tt, "Send feedback")
	settles(t, tt, "thanks")
	if !sent || rating != -1 || reason != 1 || !tt.HasText("Thanks for the feedback") {
		t.Errorf("rating %d reason %d sent %v texts %q", rating, reason, sent, tt.Texts())
	}
	cues(t, before, sound.Toggle, sound.Select, sound.Send)
	quiet(t, tt)
}

func TestStreamCode(t *testing.T) {
	code := "package main\n\nfunc main() {\n\tprintln(\"hi\")\n}\n"
	done := false
	tt := ui.NewTester(padded(func() {
		_, cp := StreamCode("go", code, func() bool { return done }, StreamCodeOptions{})
		_ = cp
	}), 500, 400)
	tt.Advance(130 * time.Millisecond)
	if strings.Contains(strings.Join(tt.Texts(), " "), "println") {
		t.Errorf("revealed everything: %q", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if !tt.HasText("    println(\"hi\")") || !tt.HasText("5") {
		t.Errorf("stream %q", tt.Texts())
	}
	done = true
	settles(t, tt, "stream")
	before := baseline()
	click(t, tt, "Copy")
	if tt.Clipboard() != code {
		t.Errorf("clipboard %q", tt.Clipboard())
	}
	cues(t, before, sound.Pop)
	panics(t, "empty code", func() { render(func() { StreamCode("go", "", func() bool { return false }, StreamCodeOptions{}) }) })
}

func TestSearchSteps(t *testing.T) {
	steps := []SearchStep{{Label: "Searching", Count: 12, State: StepDone}, {Label: "Reading", Count: 3, State: StepRunning}, {Label: "Writing"}}
	tt := ui.NewTester(padded(func() { SearchSteps("Research", steps) }), 600, 200)
	if !tt.HasText("12") || !tt.HasText("Reading") || !moves(tt, 200*time.Millisecond) {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "negative count", func() {
		render(func() { SearchSteps("S", []SearchStep{{Label: "x", Count: -1}}) })
	})
}

func TestImageGenerating(t *testing.T) {
	progress := 0.4
	tt := ui.NewTester(padded(func() { ImageGenerating("A lighthouse at dusk", func() float64 { return progress }) }), 500, 450)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("40%") || !tt.HasText("A lighthouse at dusk") || !moves(tt, 200*time.Millisecond) {
		t.Errorf("texts %q", tt.Texts())
	}
	progress = 1
	settles(t, tt, "finished image")
	panics(t, "over one", func() { render(func() { ImageGenerating("x", func() float64 { return 2 }) }) })
}

func TestAgentHandoff(t *testing.T) {
	at := time.Date(2026, 10, 24, 9, 30, 0, 0, time.Local)
	tt := ui.NewTester(padded(func() { AgentHandoff("Researcher", "Writer", "Sources gathered", at) }), 600, 300)
	if !tt.HasText("Researcher") || !tt.HasText("Sources gathered") || !moves(tt, 200*time.Millisecond) {
		t.Errorf("texts %q", tt.Texts())
	}
	settles(t, tt, "handoff")
	panics(t, "zero time", func() { render(func() { AgentHandoff("a", "b", "", time.Time{}) }) })
}

func TestStopButton(t *testing.T) {
	running, changed := true, 0
	tt := ui.NewTester(padded(func() {
		StopButton(func() bool { return running }, StopButtonOptions{}).OnChange(func() { changed++ })
	}), 300, 200)
	if !moves(tt, 200*time.Millisecond) {
		t.Error("stop does not pulse")
	}
	before := baseline()
	click(t, tt, "Stop")
	if changed != 1 {
		t.Fatalf("changed %d", changed)
	}
	cues(t, before, sound.Close)
	running = false
	settles(t, tt, "stopped")
	again := baseline()
	click(t, tt, "Stop")
	cues(t, again)
	if changed != 1 {
		t.Error("disabled stop reported a change")
	}
}

// running 原先只被轮询却没接进属性读数：停下后禁用态冻结，重新运行也不能恢复。
func TestStopButtonFollowsRunning(t *testing.T) {
	running, changed := false, 0
	const label = "Cancel run"
	tt := ui.NewTester(padded(func() {
		StopButton(func() bool { return running }, StopButtonOptions{Label: label}).OnChange(func() { changed++ })
	}), 300, 200)
	want := func(on bool, notifications int) {
		t.Helper()
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Advance(time.Second)
		info, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || info.Disabled != !on || changed != notifications {
			t.Errorf("running=%v Disabled=%v 存在=%v 通知=%d，期望 %v/%d", running, info.Disabled, ok, changed, on, notifications)
		}
	}
	want(false, 0)
	click(t, tt, label)
	want(false, 0)
	running = true
	want(true, 0)
	click(t, tt, label)
	want(true, 1)
	running = false
	want(false, 1)
	click(t, tt, label)
	want(false, 1)
	running = true
	want(true, 1)
	click(t, tt, label)
	want(true, 2)
	quiet(t, tt)
}

func TestPromptHistory(t *testing.T) {
	entries := []string{"Draft the deck", "Review the brief", "Plan the sprint"}
	at, changed := 0, 0
	tt := ui.NewTester(padded(func() {
		PromptHistory(entries, &at, PromptHistoryOptions{}).OnChange(func() { changed++ })
	}), 500, 300)
	settles(t, tt, "history")
	if !tt.HasText("1 of 3") || !tt.HasText("Plan the sprint") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Older")
	if at != 1 || changed != 1 || !tt.HasText("2 of 3") {
		t.Fatalf("at %d changed %d texts %q", at, changed, tt.Texts())
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	if at != 2 {
		t.Errorf("up keys left at %d", at)
	}
	tt.Key(0, ui.KeyDown)
	if at != 1 {
		t.Errorf("down key left at %d", at)
	}
	cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	panics(t, "bad position", func() {
		n := 3
		render(func() { PromptHistory(entries, &n, PromptHistoryOptions{}) })
	})
}

func TestAgentWelcome(t *testing.T) {
	chosen, changed := -1, 0
	prompts := []Suggestion{{Text: "Draft the deck", Icon: "presentation"}, {Text: "Plan a trip", Icon: "map"}}
	caps := []Capability{{Icon: "search", Title: "Research", Text: "Reads the web"}, {Icon: "code", Title: "Code"}}
	tt := ui.NewTester(padded(func() {
		AgentWelcome("Good morning, Ana", prompts, caps, &chosen, AgentWelcomeOptions{Subtitle: "How can I help?"}).OnChange(func() { changed++ })
	}), 700, 500)
	sync(tt)
	settles(t, tt, "welcome")
	if !tt.HasText("Reads the web") || !tt.HasText("How can I help?") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Plan a trip")
	if chosen != 1 || changed != 1 {
		t.Errorf("chosen %d changed %d", chosen, changed)
	}
	cues(t, before, sound.Tap)
}

// 选中哪一条得跟着宿主的 *chosen 走。件原先在装配那一眼把 on 抄成 bool：
// Checked 定死为假，两路补间的目标里一个信号也没读到——点了不亮，
// 宿主绕过点击回填选也一样。
func TestAgentWelcomeChoiceFollows(t *testing.T) {
	chosen := 0
	prompts := []Suggestion{{Text: "Draft the deck", Icon: "presentation"}, {Text: "Plan a trip", Icon: "map"}}
	tt := ui.NewTester(padded(func() {
		AgentWelcome("Good morning, Ana", prompts, nil, &chosen, AgentWelcomeOptions{})
	}), 700, 500)
	sync(tt)
	settles(t, tt, "welcome")
	if !tt.Checked("Draft the deck") || tt.Checked("Plan a trip") {
		t.Fatal("没照装配时的 *chosen 报选中")
	}
	click(t, tt, "Plan a trip")
	sync(tt)
	settles(t, tt, "chose")
	if !tt.Checked("Plan a trip") || tt.Checked("Draft the deck") {
		t.Errorf("点了另一条: trip=%v deck=%v", tt.Checked("Plan a trip"), tt.Checked("Draft the deck"))
	}
	// 宿主在外部回填选择，亮的那一条得跟着换回去。
	chosen = 0
	sync(tt)
	settles(t, tt, "host")
	if !tt.Checked("Draft the deck") || tt.Checked("Plan a trip") {
		t.Errorf("宿主回填之后: deck=%v trip=%v", tt.Checked("Draft the deck"), tt.Checked("Plan a trip"))
	}
	quiet(t, tt)
}

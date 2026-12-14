package agent

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestPromptBox(t *testing.T) {
	draft, changed := "", 0
	var sent []string
	tt := ui.NewTester(padded(func() {
		root, _, _ := PromptBox(&draft, "GPT-6.1", func(s string) { sent = append(sent, s) }, PromptBoxOptions{})
		root.OnChange(func() { changed++ })
	}), 500, 300)
	settles(t, tt, "prompt box")
	if !tt.HasText("GPT-6.1") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Ask anything")
	tt.Type("review the deck")
	if changed == 0 {
		t.Fatal("typing did not report a change")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if len(sent) != 1 || sent[0] != "review the deck" || draft != "" {
		t.Fatalf("sent %q draft %q", sent, draft)
	}
	cues(t, before, sound.Send)
	again := baseline()
	click(t, tt, "Attach")
	cues(t, again, sound.Tap)
	panics(t, "empty model", func() {
		render(func() { PromptBox(&draft, "", func(string) {}, PromptBoxOptions{}) })
	})
	panics(t, "nil send", func() {
		render(func() { PromptBox(&draft, "m", nil, PromptBoxOptions{}) })
	})
}

func TestStreamText(t *testing.T) {
	text := "one two three four five six seven eight nine ten"
	done := false
	tt := ui.NewTester(padded(func() { StreamText(text, done) }), 500, 200)
	joined := func() string { return strings.Join(tt.Texts(), " ") }
	first := joined()
	tt.Advance(700 * time.Millisecond)
	second := joined()
	if len(second) <= len(first) {
		t.Errorf("text did not grow: %q then %q", first, second)
	}
	if strings.Contains(second, "nine ten") {
		t.Errorf("revealed everything: %q", second)
	}
	spaced := "one\n  two\tthree four"
	st2 := ui.NewTester(padded(func() { StreamText(spaced, false) }), 500, 200)
	st2.Advance(170 * time.Millisecond)
	for _, x := range st2.Texts() {
		if x == "StreamText" {
			continue
		}
		if !strings.HasPrefix(spaced, x) {
			t.Errorf("%q is not a prefix of %q", x, spaced)
		}
	}
	tt.Advance(2 * time.Second)
	if !strings.Contains(joined(), "nine ten") || !tt.FrameRequested() {
		t.Errorf("stream %q pending %v", joined(), tt.FrameRequested())
	}
	done = true
	settles(t, tt, "stream")
	if !strings.Contains(joined(), "nine ten") {
		t.Errorf("final %q", joined())
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	done = false
	if !strings.Contains(joined(), "nine ten") {
		t.Errorf("reduced motion %q", joined())
	}
}

func TestThinking(t *testing.T) {
	var base time.Time
	tt := ui.NewTester(padded(func() {
		c := ui.Current()
		if base.IsZero() {
			base = c.Now()
		}
		Thinking(base, ThinkingOptions{})
	}), 400, 200)
	if !tt.HasText("Thinking") || !tt.HasText("0s") {
		t.Errorf("texts %q", tt.Texts())
	}
	if !moves(tt, 300*time.Millisecond) {
		t.Error("label does not shimmer")
	}
	tt.Advance(2100 * time.Millisecond)
	if !tt.HasText("2s") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "zero time", func() { render(func() { Thinking(time.Time{}, ThinkingOptions{}) }) })
}

func TestReasoning(t *testing.T) {
	open, changed := false, 0
	tt := ui.NewTester(padded(func() {
		Reasoning("Noon suits all three calendars.", &open, ReasoningOptions{Took: 12 * time.Second}).OnChange(func() { changed++ })
	}), 500, 300)
	settles(t, tt, "reasoning")
	if !tt.HasText("Thought for 12s") || tt.HasText("Noon suits all three calendars.") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Thought for 12s")
	settles(t, tt, "open reasoning")
	if !open || changed != 1 || !tt.HasText("Noon suits all three calendars.") {
		t.Errorf("open %v changed %d texts %q", open, changed, tt.Texts())
	}
	cues(t, before, sound.Toggle)
	// 箭头那圈补间原先读的是 *open 本身：补间在装配期登记，读数里一个信号都没有
	// 就再也不会跑第二次，面板开了箭头还指着下。
	quiet(t, tt)
	plain := ui.NewTester(padded(func() { Reasoning("x", &open, ReasoningOptions{}) }), 300, 200)
	if !plain.HasText("Reasoning") {
		t.Errorf("plain %q", plain.Texts())
	}
	panics(t, "negative time", func() {
		render(func() { Reasoning("x", &open, ReasoningOptions{Took: -time.Second}) })
	})
}

func TestToolCall(t *testing.T) {
	open, state, changed := false, StepRunning, 0
	tt := ui.NewTester(padded(func() {
		ToolCall("web_search", `{"query":"launch deck"}`, func() StepState { return state }, &open, ToolCallOptions{}).OnChange(func() { changed++ })
	}), 500, 300)
	if !tt.HasText("Running") || !tt.FrameRequested() {
		t.Fatalf("running %q pending %v", tt.Texts(), tt.FrameRequested())
	}
	before := baseline()
	click(t, tt, "web_search")
	tt.Advance(time.Second)
	if !open || changed != 1 || !tt.HasText("Input") {
		t.Fatalf("open %v changed %d texts %q", open, changed, tt.Texts())
	}
	cues(t, before, sound.Toggle)
	state = StepDone
	settles(t, tt, "done call")
	if !tt.HasText("Done") || tt.HasText("Running") {
		t.Errorf("done %q", tt.Texts())
	}
	state = StepFailed
	sync(tt)
	if !tt.HasText("Failed") {
		t.Errorf("failed %q", tt.Texts())
	}
	// 同上：ToolCall 的箭头也读着 *open，开了不转就没人发现。
	quiet(t, tt)
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), `ToolCall "web_search"`) {
			t.Errorf("bad state panic %v", r)
		}
	}()
	render(func() {
		ToolCall("web_search", "", func() StepState { return StepFailed + 1 }, &open, ToolCallOptions{})
	})
}

func TestToolResult(t *testing.T) {
	open, changed := false, 0
	body := "deck-v3.html\ndeck-notes.md\nlaunch-plan.pdf\n"
	tt := ui.NewTester(padded(func() {
		root, _ := ToolResult("list_files", body, &open, ToolResultOptions{})
		root.OnChange(func() { changed++ })
	}), 500, 400)
	settles(t, tt, "result")
	if !tt.HasText("3 lines") || tt.HasText("deck-v3.html\ndeck-notes.md\nlaunch-plan.pdf\n") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "list_files")
	settles(t, tt, "open result")
	if !open || changed != 1 || !tt.HasText(body) {
		t.Errorf("open %v changed %d texts %q", open, changed, tt.Texts())
	}
	click(t, tt, "Copy")
	if tt.Clipboard() != body {
		t.Errorf("clipboard %q", tt.Clipboard())
	}
	cues(t, before, sound.Toggle, sound.Pop)
	// ToolResult 的箭头同样：折叠体跟着 ogen 开了，箭头却停在装配那一刻。
	quiet(t, tt)
}

func TestPlan(t *testing.T) {
	steps := []PlanStep{
		{Title: "Read the brief", State: StepDone},
		{Title: "Draft the deck", Detail: "12 slides", State: StepRunning},
		{Title: "Review together", State: StepPending},
	}
	tt := ui.NewTester(padded(func() { Plan("Launch plan", steps, PlanOptions{}) }), 500, 400)
	if !tt.HasText("1 of 3 done") || !tt.HasText("12 slides") || !tt.FrameRequested() {
		t.Fatalf("texts %q pending %v", tt.Texts(), tt.FrameRequested())
	}
	steps[1].State, steps[2].State = StepDone, StepDone
	settles(t, tt, "finished plan")
	if !tt.HasText("3 of 3 done") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "no title", func() {
		render(func() { Plan("P", []PlanStep{{}}, PlanOptions{}) })
	})
}

func TestTaskProgress(t *testing.T) {
	steps := []string{"Gather notes", "Outline", "Draft slides", "Polish"}
	current := 2
	tt := ui.NewTester(padded(func() { TaskProgress("Launch deck", steps, func() int { return current }, TaskProgressOptions{}) }), 500, 250)
	for _, s := range []string{"50%", "Draft slides", "Step 3 of 4"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
	current = 4
	settles(t, tt, "finished task")
	if !tt.HasText("100%") || !tt.HasText("Finished") || !tt.HasText("Step 4 of 4") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "past the end", func() {
		render(func() { TaskProgress("T", steps, func() int { return 5 }, TaskProgressOptions{}) })
	})
}

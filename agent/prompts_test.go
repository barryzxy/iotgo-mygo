package agent

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSuggestions(t *testing.T) {
	draft, changed := "", 0
	prompts := []Suggestion{{Text: "Summarize the thread", Icon: "list"}, {Text: "Draft a reply", Icon: "pen-line"}}
	tt := ui.NewTester(padded(func() {
		Suggestions("Starters", prompts, &draft).OnChange(func() { changed++ })
	}), 500, 200)
	settles(t, tt, "suggestions")
	before := baseline()
	click(t, tt, "Draft a reply")
	if draft != "Draft a reply" || changed != 1 {
		t.Fatalf("draft %q changed %d", draft, changed)
	}
	click(t, tt, "Draft a reply")
	if changed != 1 {
		t.Error("refilling the same prompt reported a change")
	}
	cues(t, before, sound.Tap)
	long := []Suggestion{{Text: "Summarize every message in this thread and list each open decision with its owner", Icon: "list"}}
	narrow := ui.NewTester(func() {
		ui.Column().Style(s.Width(240)).Children(func() { Suggestions("Long", long, &draft) })
	}, 400, 200)
	if r := find(t, narrow, long[0].Text); r.X+r.W > 240 {
		t.Errorf("long chip overflows to %v", r.X+r.W)
	}
	panics(t, "no icon", func() {
		render(func() { Suggestions("S", []Suggestion{{Text: "x"}}, &draft) })
	})
}

func TestPromptLibrary(t *testing.T) {
	query, chosen, changed := "", -1, 0
	prompts := []SavedPrompt{
		{Title: "Release note", Body: "Write a release note from these commits.", Tag: "Writing"},
		{Title: "Code review", Body: "Review this pull request for bugs.", Tag: "Engineering"},
	}
	tt := ui.NewTester(padded(func() {
		root, _ := PromptLibrary("Library", prompts, &query, &chosen, PromptLibraryOptions{})
		root.OnChange(func() { changed++ })
	}), 500, 400)
	settles(t, tt, "library")
	if !tt.HasText("Engineering") || !tt.HasText("Review this pull request for bugs.") {
		t.Fatalf("texts %q", tt.Texts())
	}
	query = "pull request"
	sync(tt)
	if tt.HasText("Release note") || !tt.HasText("Code review") {
		t.Errorf("body search %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Code review")
	if chosen != 1 || changed != 1 {
		t.Errorf("chosen %d changed %d", chosen, changed)
	}
	cues(t, before, sound.Select)
	query = "zzz"
	sync(tt)
	if !tt.HasText("No prompts match") {
		t.Errorf("empty %q", tt.Texts())
	}
	reordered := ui.NewTester(padded(func() {
		PromptLibrary("Library", prompts, &query, &chosen, PromptLibraryOptions{})
	}), 500, 400)
	query, chosen = "", -1
	settles(t, reordered, "library")
	r := find(t, reordered, "Release note")
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	reordered.Press(pt, 0)
	prompts[0], prompts[1] = prompts[1], prompts[0]
	r = find(t, reordered, "Release note")
	pt = ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	reordered.Release(pt)
	sync(reordered)
	if chosen != 1 {
		t.Errorf("chosen %d, want Release note at 1", chosen)
	}
	panics(t, "no body", func() {
		render(func() {
			PromptLibrary("L", []SavedPrompt{{Title: "x"}}, &query, &chosen, PromptLibraryOptions{})
		})
	})
}

func TestArtifact(t *testing.T) {
	tt := ui.NewTester(padded(func() {
		Artifact("launch-deck.html", Web, "HTML · 18 KB", ArtifactOptions{})
	}), 500, 300)
	settles(t, tt, "artifact")
	if !tt.HasText("HTML · 18 KB") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Open")
	cues(t, before, sound.Open)
	panics(t, "bad kind", func() {
		render(func() { Artifact("x", Web+1, "", ArtifactOptions{}) })
	})
}

func TestApproval(t *testing.T) {
	for _, tc := range []struct {
		button string
		want   Decision
		cue    sound.Cue
		shown  string
	}{{"Allow", Allowed, sound.Success, "Allowed"}, {"Deny", Denied, sound.Close, "Denied"}} {
		decision, changed := Undecided, 0
		tt := ui.NewTester(padded(func() {
			root, _, _ := Approval("shell", "git push origin main", "Publishes 3 commits.", &decision, ApprovalOptions{})
			root.OnChange(func() { changed++ })
		}), 500, 400)
		settles(t, tt, "approval")
		before := baseline()
		click(t, tt, tc.button)
		if decision != tc.want || changed != 1 {
			t.Fatalf("%s: decision %d changed %d", tc.button, decision, changed)
		}
		settles(t, tt, "decided approval")
		if !tt.HasText(tc.shown) || tt.HasText("Deny") {
			t.Errorf("%s: texts %q", tc.button, tt.Texts())
		}
		cues(t, before, tc.cue)
		// 边框色原先只读 *decision 本身，没读 dgen：点了 Allow 也不换色，
		// 因为那条补间在装配期登记完就再也不会跑第二次。
		quiet(t, tt)
	}
	panics(t, "nil decision", func() {
		render(func() { Approval("shell", "ls", "", nil, ApprovalOptions{}) })
	})
}

func TestBranches(t *testing.T) {
	current, total := 2, 3
	tt := ui.NewTester(padded(func() {
		Branches(&current, total, BranchesOptions{})
	}), 400, 200)
	settles(t, tt, "branches")
	if !tt.HasText("2 / 3") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Next")
	if current != 3 {
		t.Fatalf("current %d", current)
	}
	click(t, tt, "Next")
	if current != 3 {
		t.Error("moved past the last branch")
	}
	click(t, tt, "Previous")
	click(t, tt, "Previous")
	if current != 1 {
		t.Errorf("current %d", current)
	}
	cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	panics(t, "zero current", func() {
		n := 0
		render(func() { Branches(&n, 3, BranchesOptions{}) })
	})
	panics(t, "zero total", func() {
		n := 1
		render(func() { Branches(&n, 0, BranchesOptions{}) })
	})
}

func TestAnswerActions(t *testing.T) {
	vote, changed, retries := 0, 0, 0
	tt := ui.NewTester(padded(func() {
		root, _, retry := AnswerActions("The deck is ready.", &vote, AnswerActionsOptions{})
		root.OnChange(func() { changed++ })
		retry.OnClick(func() {
			retries++
			sound.Play(sound.Pop)
		})
	}), 500, 200)
	settles(t, tt, "actions")
	before := baseline()
	click(t, tt, "Like")
	if vote != 1 || changed != 1 {
		t.Fatalf("vote %d changed %d", vote, changed)
	}
	click(t, tt, "Like")
	if vote != 0 {
		t.Errorf("vote %d after un-like", vote)
	}
	click(t, tt, "Dislike")
	if vote != -1 {
		t.Errorf("vote %d", vote)
	}
	click(t, tt, "Retry")
	if retries != 1 {
		t.Errorf("retries %d", retries)
	}
	click(t, tt, "Copy")
	if tt.Clipboard() != "The deck is ready." {
		t.Errorf("clipboard %q", tt.Clipboard())
	}
	cues(t, before, sound.Pop, sound.Pop, sound.Pop, sound.Pop, sound.Pop)
	panics(t, "bad vote", func() {
		v := 2
		render(func() { AnswerActions("x", &v, AnswerActionsOptions{}) })
	})
}

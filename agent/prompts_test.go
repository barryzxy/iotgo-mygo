package agent

import (
	"fmt"
	"testing"
	"time"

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
	// 起手都没填过草稿，所以一颗 chip 也不该是挑中的。
	wantChecked(t, tt, "Summarize the thread", false)
	wantChecked(t, tt, "Draft a reply", false)
	before := baseline()
	click(t, tt, "Draft a reply")
	if draft != "Draft a reply" || changed != 1 {
		t.Fatalf("draft %q changed %d", draft, changed)
	}
	// 高亮得跟着 *draft 走：填上的那颗亮，另一颗灭，而不是停在装配那一轮读到的值上。
	wantChecked(t, tt, "Draft a reply", true)
	wantChecked(t, tt, "Summarize the thread", false)
	// 草稿是宿主的：PromptBox 那一类调用点从别处换掉它，chip 也得跟着换一颗亮。
	draft = "Summarize the thread"
	wantChecked(t, tt, "Summarize the thread", true)
	wantChecked(t, tt, "Draft a reply", false)
	draft = "Draft a reply"
	tt.Advance(2 * time.Second)
	click(t, tt, "Draft a reply")
	if changed != 1 {
		t.Error("refilling the same prompt reported a change")
	}
	cues(t, before, sound.Tap)
	// 选中那颗的描边与底色两条补间原先读的是装配轮定下的 on，目标永不改口；
	// 巡检正是靠这条 never run again 把它报出来的，映成信号后才干净。
	quiet(t, tt)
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
	// 勾选与底色都只读选中镜像：岛的重建键里 fmt.Sprint(*chosen) 原本是一次未跟踪裸读，
	// 所以宿主从别处把 chosen 换成另一条时，界面仍亮着原先那条。
	wantChecked(t, tt, "Code review", true)
	query = ""
	tt.Advance(time.Second)
	// 先把 query 改回空让两行都长出来，再单独写一次 chosen：这一轮没有别的读数替它说话。
	chosen = 0
	tt.Advance(time.Second)
	wantChecked(t, tt, "Release note", true)
	wantChecked(t, tt, "Code review", false)
	query = "zzz"
	sync(tt)
	if !tt.HasText("No prompts match") {
		t.Errorf("empty %q", tt.Texts())
	}
	quiet(t, tt)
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
	// 换序保住的是选中身份，高亮要落到新下标那一行；只认旧位置的话这里仍亮着另一条。
	wantChecked(t, reordered, "Release note", true)
	wantChecked(t, reordered, "Code review", false)
	quiet(t, reordered)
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

// 翻页原先只改宿主值，数字、无障碍名与 Disabled 都冻在初值；外写也不能伪造用户通知。
func TestBranchesFollowsPosition(t *testing.T) {
	current, changed, seen := 2, 0, 0
	const total = 3
	o := BranchesOptions{Format: "Branch %d of %d", Back: "Back", Forth: "Forward"}
	tt := ui.NewTester(padded(func() {
		root, _, _ := Branches(&current, total, o)
		root.OnChange(func() {
			changed++
			seen = current
		})
	}), 400, 200)
	want := func(n, notifications int) {
		t.Helper()
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Advance(200 * time.Millisecond)
		label := fmt.Sprintf(o.Format, n, total)
		if current != n || !tt.HasText(label) || changed != notifications {
			t.Errorf("位次=%d texts=%q 通知=%d，期望 %d/%d", current, tt.Texts(), changed, n, notifications)
		}
		if _, ok := tt.AccessByRole(ui.RoleGroup, label); !ok {
			t.Errorf("位次 %d 的无障碍名未更新", n)
		}
		for _, b := range []struct {
			label    string
			disabled bool
		}{{o.Back, n == 1}, {o.Forth, n == total}} {
			info, ok := tt.AccessByRole(ui.RoleButton, b.label)
			if !ok || info.Disabled != b.disabled {
				t.Errorf("%s Disabled=%v 存在=%v，期望 %v", b.label, info.Disabled, ok, b.disabled)
			}
		}
	}
	for i, step := range []struct {
		label string
		n     int
	}{{o.Forth, 3}, {o.Back, 2}, {o.Back, 1}, {o.Forth, 2}, {o.Forth, 3}} {
		click(t, tt, step.label)
		want(step.n, i+1)
		if seen != step.n {
			t.Errorf("通知读到 %d，期望 %d", seen, step.n)
		}
	}
	click(t, tt, o.Forth)
	want(3, 5)
	current = 1
	want(1, 5)
	click(t, tt, o.Back)
	want(1, 5)
	click(t, tt, o.Forth)
	want(2, 6)
	quiet(t, tt)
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
	wantChecked(t, tt, "Like", false)
	wantChecked(t, tt, "Dislike", false)
	before := baseline()
	click(t, tt, "Like")
	if vote != 1 || changed != 1 {
		t.Fatalf("vote %d changed %d", vote, changed)
	}
	// 两颗的勾选与墨色都得跟着 *vote 现问，否则点了像没点。
	wantChecked(t, tt, "Like", true)
	wantChecked(t, tt, "Dislike", false)
	click(t, tt, "Like")
	if vote != 0 {
		t.Errorf("vote %d after un-like", vote)
	}
	wantChecked(t, tt, "Like", false)
	wantChecked(t, tt, "Dislike", false)
	click(t, tt, "Dislike")
	if vote != -1 {
		t.Errorf("vote %d", vote)
	}
	wantChecked(t, tt, "Like", false)
	wantChecked(t, tt, "Dislike", true)
	// 宿主从别处写了历史投票，两颗也要换过来。
	vote = 1
	wantChecked(t, tt, "Like", true)
	wantChecked(t, tt, "Dislike", false)
	vote = -1
	tt.Advance(2 * time.Second)
	click(t, tt, "Retry")
	if retries != 1 {
		t.Errorf("retries %d", retries)
	}
	click(t, tt, "Copy")
	if tt.Clipboard() != "The deck is ready." {
		t.Errorf("clipboard %q", tt.Clipboard())
	}
	cues(t, before, sound.Pop, sound.Pop, sound.Pop, sound.Pop, sound.Pop)
	// 两颗的墨色补间原先读的是装配轮定下的 up / down，目标永不再改；映成信号后才过得了巡检。
	quiet(t, tt)
	panics(t, "bad vote", func() {
		v := 2
		render(func() { AnswerActions("x", &v, AnswerActionsOptions{}) })
	})
}

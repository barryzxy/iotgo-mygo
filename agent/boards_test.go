package agent

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestAgentAvatar(t *testing.T) {
	working := true
	tt := ui.NewTester(padded(func() { AgentAvatar("Planner Bot", nil, func() bool { return working }) }), 300, 200)
	if !tt.HasText("PB") || !moves(tt, 300*time.Millisecond) {
		t.Errorf("working avatar %q does not spin", tt.Texts())
	}
	working = false
	settles(t, tt, "idle avatar")
	panics(t, "no name", func() { render(func() { AgentAvatar("", nil, func() bool { return false }) }) })
}

func TestVoiceOrb(t *testing.T) {
	quietLevel, loudLevel := 0.05, 0.95
	quietTT := ui.NewTester(padded(func() {
		VoiceOrb(func() float64 { return quietLevel }, VoiceOrbOptions{})
	}), 300, 300)
	quietTT.Advance(time.Second)
	accent := orbInk(quietTT)
	quiet := inked(quietTT, accent)
	loudTT := ui.NewTester(padded(func() {
		VoiceOrb(func() float64 { return loudLevel }, VoiceOrbOptions{})
	}), 300, 300)
	loudTT.Advance(time.Second)
	if loud := inked(loudTT, accent); loud <= quiet {
		t.Errorf("core did not grow: %d then %d pixels", quiet, loud)
	}
	if !moves(loudTT, 300*time.Millisecond) {
		t.Error("orb does not breathe")
	}
	panics(t, "over one", func() { render(func() { VoiceOrb(func() float64 { return 1.5 }, VoiceOrbOptions{}) }) })
}

// inked counts pixels near ink.
func inked(tt *ui.Tester, ink s.Color) int {
	img, want, n := tt.Image(), rgba(ink), 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if p := img.RGBAAt(x, y); near(p.R, want.R) && near(p.G, want.G) && near(p.B, want.B) {
				n++
			}
		}
	}
	return n
}

func TestMemories(t *testing.T) {
	facts := []Memory{{Fact: "Prefers metric units", Saved: "Saved 2 days ago"}, {Fact: "Works in Lisbon"}}
	changed := 0
	tt := ui.NewTester(padded(func() {
		Memories("Memory", &facts, MemoriesOptions{}).OnChange(func() { changed++ })
	}), 500, 400)
	settles(t, tt, "memories")
	if !tt.HasText("2 remembered") || !tt.HasText("Saved 2 days ago") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Forget Prefers metric units")
	if len(facts) != 1 || facts[0].Fact != "Works in Lisbon" || changed != 1 {
		t.Fatalf("facts %v changed %d", facts, changed)
	}
	click(t, tt, "Forget Works in Lisbon")
	settles(t, tt, "empty memories")
	if !tt.HasText("Nothing remembered yet") {
		t.Errorf("texts %q", tt.Texts())
	}
	cues(t, before, sound.Delete, sound.Delete)
	panics(t, "duplicate", func() {
		dup := []Memory{{Fact: "a"}, {Fact: "a"}}
		render(func() { Memories("M", &dup, MemoriesOptions{}) })
	})
}

func TestAgentStatus(t *testing.T) {
	state := Working
	tt := ui.NewTester(padded(func() { AgentStatus(func() RunState { return state }, AgentStatusOptions{}) }), 300, 200)
	if !tt.HasText("Working") || !moves(tt, 300*time.Millisecond) {
		t.Errorf("working status %q does not pulse", tt.Texts())
	}
	state = Blocked
	settles(t, tt, "blocked status")
	if !tt.HasText("Blocked") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "unknown state", func() { render(func() { AgentStatus(func() RunState { return runStateCount }, AgentStatusOptions{}) }) })
}

func TestRunTimeline(t *testing.T) {
	steps := []RunStep{
		{Name: "Plan", Duration: 2 * time.Second, State: StepDone},
		{Name: "Search", Duration: 9 * time.Second, State: StepDone},
		{Name: "Write", Duration: 4 * time.Second, State: StepRunning},
	}
	tt := ui.NewTester(padded(func() { RunTimeline("Run", steps, RunTimelineOptions{}) }), 500, 300)
	if !tt.HasText("3 steps · 0:15") || !tt.HasText("0:09") || !moves(tt, 200*time.Millisecond) {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "zero total", func() {
		render(func() { RunTimeline("R", []RunStep{{Name: "x"}}, RunTimelineOptions{}) })
	})
}

func TestAgentBoard(t *testing.T) {
	agents := []BoardAgent{{Name: "Planner", Task: "Outline", Status: Working}, {Name: "Writer", Status: Idle}}
	tt := ui.NewTester(padded(func() { AgentBoard("Team", agents, AgentBoardOptions{}) }), 900, 400)
	tt.Advance(time.Second)
	working, _ := tt.Find("Planner")
	agents[0].Status = Done
	tt.Advance(time.Second)
	done, _ := tt.Find("Planner")
	if done.X <= working.X {
		t.Errorf("card stayed in its column: %v then %v", working, done)
	}
	if !tt.HasText("None") || !tt.HasText("Outline") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "duplicate", func() {
		render(func() { AgentBoard("T", []BoardAgent{{Name: "a"}, {Name: "a"}}, AgentBoardOptions{}) })
	})
}

func TestContextFiles(t *testing.T) {
	files := []ContextFile{{Name: "brief.pdf", Size: 248_000}, {Name: "main.go", Size: 1200}}
	changed := 0
	tt := ui.NewTester(padded(func() {
		ContextFiles("Files", &files, ContextFilesOptions{}).OnChange(func() { changed++ })
	}), 500, 200)
	settles(t, tt, "files")
	before := baseline()
	click(t, tt, "Remove brief.pdf")
	if len(files) != 1 || files[0].Name != "main.go" || changed != 1 {
		t.Errorf("files %v changed %d", files, changed)
	}
	cues(t, before, sound.Delete)
	if fileGlyph("a.go") != "file-code" || fileGlyph("a.PNG") != "file-image" || fileGlyph("a.md") != "file-text" {
		t.Error("file glyphs")
	}
}

func TestSlashCommands(t *testing.T) {
	cmds := []Command{{Name: "/deploy", Description: "Ship to production", Icon: "rocket"}, {Name: "/review", Icon: "eye"}}
	chosen, query, changed := "", "/de", 0
	tt := ui.NewTester(padded(func() {
		SlashCommands("Commands", cmds, &query, &chosen, SlashCommandsOptions{}).OnChange(func() { changed++ })
	}), 500, 300)
	settles(t, tt, "commands")
	if tt.HasText("/review") || !tt.HasText("Ship to production") {
		t.Fatalf("filter %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "/deploy")
	if chosen != "/deploy" || changed != 1 {
		t.Errorf("chosen %q changed %d", chosen, changed)
	}
	// 勾选与底色都只读选中镜像：原先 OnClick 只写 *chosen，而岛只被 *query 驱动，
	// 所以点完一颗 Checked 纹丝不动，底色那条补间也被巡检报成 never run again。
	wantChecked(t, tt, "/deploy", true)
	query = "/re"
	tt.Advance(time.Second)
	// 这一轮只动 chosen，不让 query 顺带把岛重建一次：只读指针的写法下它永远等不到下一次重建。
	chosen = "/review"
	tt.Advance(time.Second)
	wantChecked(t, tt, "/review", true)
	// 再把 query 与 chosen 改在同一帧：选中行会随岛一起长出来，那时若补间目标读的
	// 是装配那一轮的常量，巡检就在底色那行报 never run again（探针实测 HEAD 报了）。
	query = "/de"
	chosen = "/deploy"
	tt.Advance(time.Second)
	wantChecked(t, tt, "/deploy", true)
	cues(t, before, sound.Select)
	query = "/zz"
	sync(tt)
	if !tt.HasText("No matching commands") {
		t.Errorf("empty %q", tt.Texts())
	}
	quiet(t, tt)
}

func TestSystemPrompt(t *testing.T) {
	text, changed := "Be brief.", 0
	tt := ui.NewTester(padded(func() {
		SystemPrompt("System prompt", &text, SystemPromptOptions{}).OnChange(func() { changed++ })
	}), 500, 300)
	settles(t, tt, "system prompt")
	if !tt.HasText("≈ 3 tokens") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "System prompt")
	tt.Type(" Cite sources.")
	if text != "Be brief. Cite sources." || changed == 0 || !tt.HasText("≈ 6 tokens") {
		t.Errorf("text %q changed %d texts %q", text, changed, tt.Texts())
	}
	for i, cue := range sound.Recent() {
		if i >= 32-changed && cue != sound.Tick || len(before) != 32 {
			t.Errorf("cues %v after %d edits", sound.Recent(), changed)
			break
		}
	}
}

// 温度滑块原先只读初始值；宿主外写须同步滑块与档位，随后键盘操作仍只报一次新值。
func TestTemperatureFollowsHost(t *testing.T) {
	value, seen, changed := 0.5, -1.0, 0
	before := baseline()
	tt := ui.NewTester(padded(func() {
		Temperature(&value, TemperatureOptions{}).OnChange(func() { changed++; seen = value })
	}), 500, 200)
	want := func(number float64, text, mood string, notifications int) {
		t.Helper()
		tt.Advance(2 * time.Second)
		info, ok := tt.AccessByRole(ui.RoleSlider, "Temperature")
		if !ok || info.Now != number || value != number || changed != notifications || !tt.HasExactText(text) || !tt.HasExactText(mood) {
			t.Errorf("滑块=%v 存在=%v 宿主=%v 通知=%d 文本=%q，期望 %v/%d/%q/%q", info.Now, ok, value, changed, tt.Texts(), number, notifications, text, mood)
		}
	}
	value = 0.1
	want(0.1, "0.10", "Precise", 0)
	value = 0.9
	want(0.9, "0.90", "Creative", 0)
	if tt.HasExactText("Balanced") {
		t.Errorf("档位仍停在初值: %q", tt.Texts())
	}
	cues(t, before)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	want(0, "0.00", "Precise", 1)
	if seen != 0 {
		t.Errorf("通知读到旧值 %v", seen)
	}
	cues(t, before, sound.Tick)
	quiet(t, tt)
}

func TestTemperature(t *testing.T) {
	value, changed := 0.5, 0
	tt := ui.NewTester(padded(func() {
		Temperature(&value, TemperatureOptions{}).OnChange(func() { changed++ })
	}), 500, 200)
	settles(t, tt, "temperature")
	if !tt.HasText("Balanced") || !tt.HasText("0.50") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if value != 1 || changed != 1 || !tt.HasText("1.00") {
		t.Fatalf("value %v changed %d texts %q", value, changed, tt.Texts())
	}
	settles(t, tt, "creative")
	if tt.HasText("Balanced") {
		t.Errorf("mood stayed: %q", tt.Texts())
	}
	cues(t, before, sound.Tick)
	panics(t, "over one", func() {
		v := 1.5
		render(func() { Temperature(&v, TemperatureOptions{}) })
	})
}

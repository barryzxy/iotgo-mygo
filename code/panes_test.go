package code

import (
	"strings"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestSymbolSearch(t *testing.T) {
	symbols := []Symbol{
		{SymFunc, "runServer", 12},
		{SymType, "Server", 30},
		{SymVar, "port", 5},
	}
	query, chosen := "", -1
	tt := ui.NewTester(padded(func() {
		SymbolSearch("Symbols", symbols, &query, &chosen, SymbolSearchOptions{})
	}), 500, 400)
	settles(t, tt, "symbols")
	tt.Key(0, ui.KeyTab)
	tt.Type("serv")
	settles(t, tt, "typed")
	if tt.HasText("port") || !tt.HasText("runServer") || !tt.HasText("Server") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "runServer")
	if chosen != 0 {
		t.Fatalf("chosen %d", chosen)
	}
	cues(t, before, sound.Select)
	query = "zzz"
	settles(t, tt, "no match")
	if !tt.HasText("No symbols match") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "no query", func() {
		render(func() { SymbolSearch("x", symbols, nil, &chosen, SymbolSearchOptions{}) })
	})

	many := make([]Symbol, 13)
	for i := range many {
		many[i] = Symbol{Kind: SymFunc, Name: "foo", Line: i + 1}
	}
	many[2].Name = "foo1"
	collide := ui.NewTester(padded(func() {
		q, ch := "", -1
		SymbolSearch("Symbols", many, &q, &ch, SymbolSearchOptions{})
	}), 500, 500)
	settles(t, collide, "collide")
	if !collide.HasText("foo1") {
		t.Errorf("colliding names %q", collide.Texts()[:4])
	}
}

func TestBranchPicker(t *testing.T) {
	branches := []Branch{{Name: "main"}, {Name: "dev", Ahead: 2}, {Name: "feature/review", Behind: 5}}
	current, query := 0, ""
	tt := ui.NewTester(padded(func() {
		BranchPicker("Branches", branches, &current, &query, BranchPickerOptions{})
	}), 500, 300)
	settles(t, tt, "branches")
	tt.Key(0, ui.KeyTab)
	tt.Type("feat")
	settles(t, tt, "typed")
	if tt.HasText("main") || !tt.HasText("feature/review") {
		t.Errorf("texts %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	settles(t, tt, "cleared")
	before := baseline()
	click(t, tt, "dev")
	if current != 1 {
		t.Fatalf("current %d", current)
	}
	cues(t, before, sound.Select)
	panics(t, "bad current", func() {
		render(func() { BranchPicker("x", branches, &[]int{9}[0], &query, BranchPickerOptions{}) })
	})
}

func TestKeyTable(t *testing.T) {
	groups := []KeyGroup{{
		Name: "Editor",
		Shortcuts: []Shortcut{
			{"Ctrl+S", "Save the file"},
			{"Ctrl+Shift+P", "Open the palette"},
		},
	}}
	tt := ui.NewTester(padded(func() {
		KeyTable("Shortcuts", groups)
	}), 500, 300)
	tt.Frame()
	// 1.0 首次装配不走 Enter（父容器此前没布局过），分组入场只在后加的分组上出现，这组静态分组只看字。
	settles(t, tt, "keys")
	if !tt.HasText("Ctrl") || !tt.HasText("Shift") || !tt.HasText("Save the file") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "no keys", func() {
		render(func() { KeyTable("x", []KeyGroup{{"g", []Shortcut{{"", "a"}}}}) })
	})
}

func TestConsole(t *testing.T) {
	entries := []LogEntry{
		{Level: LevelLog, Text: "server started"},
		{Level: LevelWarn, Text: "slow query", Source: "db.go:88"},
		{Level: LevelError, Text: "write failed"},
	}
	filter := 7
	tt := ui.NewTester(padded(func() {
		Console("Console", entries, &filter, ConsoleOptions{})
	}), 500, 300)
	settles(t, tt, "console")
	if !tt.HasText("server started") || !tt.HasText("Error") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Log 1")
	if filter != 6 {
		t.Fatalf("filter %d", filter)
	}
	cues(t, before, sound.Toggle)
	settles(t, tt, "console")
	if tt.HasText("server started") || !tt.HasText("db.go:88") {
		t.Errorf("log row still shown %q", tt.Texts())
	}
	filter = 0
	settles(t, tt, "console")
	if !tt.HasText("No messages") {
		t.Errorf("no empty state %q", tt.Texts())
	}
	panics(t, "bad level", func() {
		render(func() {
			Console("x", []LogEntry{{Level: logLevelCount, Text: "y"}}, &filter, ConsoleOptions{})
		})
	})
}

func TestEnv(t *testing.T) {
	vars := []EnvVar{{"API_KEY", "secret-one"}, {"REGION", "us-east"}}
	shown := false
	tt := ui.NewTester(padded(func() {
		Env("Env", vars, &shown, EnvOptions{})
	}), 500, 300)
	settles(t, tt, "env")
	if tt.HasText("secret-one") || !tt.HasText("API_KEY") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Show values")
	if !shown {
		t.Fatalf("shown %v", shown)
	}
	cues(t, before, sound.Toggle)
	if !tt.HasText("secret-one") {
		t.Errorf("value still masked %q", tt.Texts())
	}
	panics(t, "empty key", func() {
		render(func() { Env("x", []EnvVar{{"", "v"}}, &shown, EnvOptions{}) })
	})
}

func TestPlayground(t *testing.T) {
	buf := editor.NewBuffer("println(\"hi\")\n")
	buf.SetLanguage(editor.LanguageFor("main.go"))
	st := &editor.State{Buffer: buf}
	output := ""
	var ran []string
	tt := ui.NewTester(padded(func() {
		Playground("Playground", st, &output, func(code string) {
			ran = append(ran, code)
			output = "hi"
		}, PlaygroundOptions{})
	}), 500, 500)
	settles(t, tt, "playground")
	start := buf.String()
	before := baseline()
	click(t, tt, "Code editor")
	tt.Type("x")
	tt.Frame()
	if got := buf.String(); len(got) != len(start)+1 || !strings.Contains(got, "x") {
		t.Fatalf("typed text did not reach the buffer: %q", got)
	}
	cues(t, before, sound.Tick)
	before = baseline()
	buf.Edit(editor.Edit{Start: 0, End: 0, Text: "// external"})
	tt.Frame()
	if !strings.HasPrefix(buf.String(), "// external") {
		t.Fatalf("programmatic edit lost: %q", buf.String())
	}
	cues(t, before, sound.Tick)
	before = baseline()
	src := buf.String()
	click(t, tt, "Run")
	if len(ran) != 1 || ran[0] != src {
		t.Fatalf("ran %q", ran)
	}
	cues(t, before, sound.Tap)
	settles(t, tt, "output")
	if !tt.HasText("hi") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "no run", func() {
		render(func() { Playground("Playground", st, &output, nil, PlaygroundOptions{}) })
	})

	calls := 0
	buf2 := editor.NewBuffer("abc")
	st2 := &editor.State{Buffer: buf2}
	st2.OnInput = func(ev editor.InputEvent) bool {
		calls++
		return false
	}
	native := ui.NewTester(padded(func() {
		CodeEditor(st2, CodeEditorOptions{})
	}), 500, 400)
	settles(t, native, "native")
	native.Key(0, ui.KeyTab)
	native.Key(0, ui.KeyRight)
	native.Frame()
	if calls == 0 || !native.HasText("Ln 1, Col 2") {
		t.Fatalf("native input broken: calls %d texts %q", calls, native.Texts())
	}

	before = baseline()
	r := find(t, tt, "Playground")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + 20})
	tt.Frame()
	buf.Edit(editor.Edit{Start: 0, End: 0, Text: "y"})
	tt.Frame()
	cues(t, before, sound.Tick)

	output = "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12"
	small := ui.NewTester(func() {
		ui.Column().Style(s.Padding(10)).Children(func() {
			Playground("Playground", st, &output, func(string) {}, PlaygroundOptions{Height: 100, OutputHeight: 60})
			ui.Text("after")
		})
	}, 500, 300)
	settles(t, small, "small")
	rootRect := find(t, small, "Playground")
	after := find(t, small, "after")
	// 输出在 ScrollView 里，长文本的排版盒可以超出裁剪框；该看的是它没把后面的内容顶下去。
	if after.Y < rootRect.Y+rootRect.H-0.5 {
		t.Errorf("output overflows: after at %v, playground ends at %v", after, rootRect.Y+rootRect.H)
	}
}

func TestEnvMaskKeepsLengthSecret(t *testing.T) {
	vars := []EnvVar{{"A", "x"}, {"B", "a much longer secret value"}}
	shown := false
	tt := ui.NewTester(padded(func() {
		Env("Env", vars, &shown, EnvOptions{})
	}), 500, 300)
	settles(t, tt, "env")
	if tt.HasText("a much longer secret value") || tt.HasText("x") {
		t.Errorf("values leak: %q", tt.Texts())
	}
	if !tt.HasText("••••••••") {
		t.Errorf("no mask: %q", tt.Texts())
	}
}

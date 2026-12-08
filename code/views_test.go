package code

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestCodeBlock(t *testing.T) {
	code := "func main() {\n\tprintln(\"hi\")\n}"
	tt := ui.NewTester(padded(func() {
		CodeBlock("go", code, CodeBlockOptions{})
	}), 500, 300)
	settles(t, tt, "block")
	if !tt.HasText("func main() {") || !tt.HasText("go") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Copy")
	if tt.Clipboard() != code {
		t.Errorf("clipboard %q", tt.Clipboard())
	}
	cues(t, before, sound.Pop)
	panics(t, "empty code", func() { render(func() { CodeBlock("go", "", CodeBlockOptions{}) }) })
}

func TestCodeEditor(t *testing.T) {
	buf := editor.NewBuffer("package main\n\n")
	buf.SetLanguage(editor.LanguageFor("main.go"))
	st := &editor.State{Buffer: buf}
	tt := ui.NewTester(padded(func() {
		CodeEditor(st, CodeEditorOptions{})
	}), 500, 400)
	settles(t, tt, "editor")
	if !tt.HasText("Go") || !tt.HasText("Ln 1, Col 1") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("x")
	tt.Frame()
	if !tt.HasText("Ln 1, Col 2") {
		t.Errorf("texts %q", tt.Texts())
	}
	cues(t, before, sound.Tick)
	recent := baseline()
	buf.Edit(editor.Edit{Start: 0, End: 0, Text: "// external\n"})
	tt.Frame()
	cues(t, recent, sound.Tick)

	recent = baseline()
	tt.KeyPress(0, ui.KeyRight)
	buf.Edit(editor.Edit{Start: 0, End: 0, Text: "z"})
	tt.Frame()
	tt.KeyRelease(0, ui.KeyRight)
	// 移动光标不改文字，但程序写缓冲仍该报到一次。
	cues(t, recent, sound.Tick)

	calls := 0
	per := ui.NewTester(padded(func() {
		st.OnInput = func(ev editor.InputEvent) bool {
			calls++
			return false
		}
		CodeEditor(st, CodeEditorOptions{})
	}), 500, 400)
	per.Frame()
	per.Key(0, ui.KeyTab)
	per.Key(0, ui.KeyX)
	per.Frame()
	if calls == 0 {
		t.Fatalf("caller hook lost: calls %d", calls)
	}
	cur := st
	swap := ui.NewTester(padded(func() {
		CodeEditor(cur, CodeEditorOptions{})
	}), 500, 400)
	swap.Frame()
	cur = &editor.State{Buffer: editor.NewBuffer("new")}
	rebuilt(swap)
	swap.Key(0, ui.KeyTab)
	swap.Type("x")
	swap.Frame()
	if !swap.HasText("Ln 1, Col 2") {
		t.Fatalf("replacement state texts %q", swap.Texts())
	}
	panics(t, "nil state", func() { render(func() { CodeEditor(nil, CodeEditorOptions{}) }) })
}

func TestCodeEditorCompositionAndMenu(t *testing.T) {
	st := &editor.State{Buffer: editor.NewBuffer("")}
	tt := ui.NewTester(padded(func() {
		CodeEditor(st, CodeEditorOptions{})
	}), 500, 400)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	before := baseline()
	tt.Compose("に", 1)
	tt.Frame()
	tt.Type("に")
	tt.Frame()
	if st.Buffer.String() != "に" {
		t.Fatalf("composition text %q", st.Buffer.String())
	}
	if recent := sound.Recent(); recent[len(recent)-1] != sound.Tick {
		t.Errorf("composition cues %v", recent)
	}

	before = baseline()
	tt.SetClipboard("menu")
	if err := tt.RightClick("Code editor"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Paste"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if st.Buffer.String() != "にmenu" {
		t.Errorf("menu paste text %q", st.Buffer.String())
	}
	cues(t, before, sound.Tick)
}

func TestCodeEditorStateCallbacks(t *testing.T) {
	a := &editor.State{Buffer: editor.NewBuffer("a")}
	b := &editor.State{Buffer: editor.NewBuffer("b")}
	aCalls, bCalls := 0, 0
	a.OnInput = func(editor.InputEvent) bool { aCalls++; return false }
	b.OnInput = func(editor.InputEvent) bool { bCalls++; return false }
	cur := a
	tt := ui.NewTester(padded(func() { CodeEditor(cur, CodeEditorOptions{}) }), 500, 400)
	tt.Frame()
	cur = b
	rebuilt(tt)
	cur = a
	rebuilt(tt)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyX)
	tt.Frame()
	if aCalls == 0 || bCalls != 0 {
		t.Errorf("callbacks A %d B %d", aCalls, bCalls)
	}
}

func TestDiffView(t *testing.T) {
	oldBuf, newBuf := editor.NewBuffer("a\nb\nc\n"), editor.NewBuffer("a\nB\nc\n")
	oldBuf.SetLanguage(editor.LanguageFor("main.go"))
	newBuf.SetLanguage(editor.LanguageFor("main.go"))
	st := &editor.DiffState{Old: oldBuf, New: newBuf}
	split := true
	tt := ui.NewTester(padded(func() {
		DiffView(st, &split, DiffViewOptions{})
	}), 600, 400)
	settles(t, tt, "diff")
	before := baseline()
	click(t, tt, "Unified")
	if split || st.Layout != editor.DiffUnified {
		t.Fatalf("split %v layout %v", split, st.Layout)
	}
	click(t, tt, "Split")
	if !split || st.Layout != editor.DiffSplit {
		t.Errorf("split %v layout %v", split, st.Layout)
	}
	cues(t, before, sound.Select, sound.Select)
	panics(t, "nil flag", func() { render(func() { DiffView(st, nil, DiffViewOptions{}) }) })
}

func TestTerminal(t *testing.T) {
	lines := []string{"building…", "done in 1.2s"}
	tt := ui.NewTester(padded(func() { Terminal("Shell", lines, TerminalOptions{}) }), 500, 300)
	tt.Frame()
	if !moves(tt, 650*time.Millisecond) {
		t.Error("caret does not blink")
	}
	if !tt.HasText("done in 1.2s") || !tt.HasText("$") {
		t.Errorf("texts %q", tt.Texts())
	}
	lines = append(lines, "test ok")
	rebuilt(tt)
	if !tt.HasText("test ok") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "no label", func() { render(func() { Terminal("", nil, TerminalOptions{}) }) })
}

func TestCommandLine(t *testing.T) {
	history := []Command{{Text: "ls", Output: "deck.md"}}
	draft := ""
	var ran []string
	tt := ui.NewTester(padded(func() {
		CommandLine("Shell", history, &draft, func(s string) { ran = append(ran, s) }, CommandLineOptions{})
	}), 500, 400)
	settles(t, tt, "prompt")
	if !tt.HasText("deck.md") || !tt.HasText("ls") || !tt.HasText("Shell") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Run a command")
	tt.Type("pwd")
	tt.Frame()
	if draft != "pwd" {
		t.Fatalf("draft %q after typing", draft)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(ran) != 1 || ran[0] != "pwd" || draft != "" {
		t.Fatalf("ran %q draft %q", ran, draft)
	}
	cues(t, before, sound.Send)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if draft != "ls" {
		t.Errorf("draft %q after Up", draft)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if draft != "" {
		t.Errorf("draft %q after Down", draft)
	}
	history = nil
	// 视图装一次就拿着当时的历史：宿主再清空切片，回看仍然走旧的那份。
	tt.Frame()
	click(t, tt, "Run a command")
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	// 发送一声；回看的 Up/Down 各响一声，清空历史后再回看又各一声。
	cues(t, before, sound.Send, sound.Tick, sound.Tick, sound.Tick, sound.Tick)
	panics(t, "nil run", func() { render(func() { CommandLine("x", nil, &draft, nil, CommandLineOptions{}) }) })
}

func TestCodeTabs(t *testing.T) {
	files := []CodeFile{
		{Name: "main.go", Lang: "go", Code: "package main"},
		{Name: "util.go", Lang: "go", Code: "package util"},
	}
	current := 0
	tt := ui.NewTester(padded(func() {
		CodeTabs(files, &current)
	}), 500, 300)
	settles(t, tt, "tabs")
	if !tt.HasText("package main") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "util.go")
	if current != 1 || !tt.HasText("package util") {
		t.Fatalf("current %d texts %q", current, tt.Texts())
	}
	cues(t, before, sound.Select)
	panics(t, "bad tab", func() {
		n := 2
		render(func() { CodeTabs(files, &n) })
	})
}

func TestFileHeader(t *testing.T) {
	tt := ui.NewTester(padded(func() {
		FileHeader("cmd/gallery/main.go", "Go", FileHeaderOptions{})
	}), 500, 200)
	settles(t, tt, "header")
	before := baseline()
	click(t, tt, "Copy path")
	if tt.Clipboard() != "cmd/gallery/main.go" {
		t.Errorf("clipboard %q", tt.Clipboard())
	}
	cues(t, before, sound.Pop)
	panics(t, "empty path", func() { render(func() { FileHeader("", "Go", FileHeaderOptions{}) }) })
}

func TestSnippet(t *testing.T) {
	code := "http.ListenAndServe(\":8080\", nil)"
	tt := ui.NewTester(padded(func() {
		Snippet("Serve the gallery", "go", code, SnippetOptions{})
	}), 500, 300)
	settles(t, tt, "snippet")
	before := baseline()
	click(t, tt, "Copy")
	if tt.Clipboard() != code {
		t.Errorf("clipboard %q", tt.Clipboard())
	}
	cues(t, before, sound.Pop)
	panics(t, "empty title", func() { render(func() { Snippet("", "go", "x", SnippetOptions{}) }) })
}

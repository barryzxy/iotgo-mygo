package code

import (
	"image/color"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestLineHighlight(t *testing.T) {
	tt := ui.NewTester(padded(func() {
		LineHighlight("go", "one\ntwo\nthree", []int{2})
	}), 500, 300)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Error("marked line does not pulse")
	}
	r := find(t, tt, "two")
	other := find(t, tt, "one")
	px := func(r ui.Rect) color.RGBA { return tt.Image().RGBAAt(int(r.X+r.W+8), int(r.Y+r.H/2)) }
	pulsing := px(r)
	settles(t, tt, "lines")
	if px(r) == pulsing {
		t.Error("the pulse never fades")
	}
	if px(r) == px(other) {
		t.Error("the marked line loses its tint after the pulse")
	}
	panics(t, "mark out of range", func() {
		render(func() { LineHighlight("go", "one", []int{2}) })
	})
	panics(t, "duplicate mark", func() {
		render(func() { LineHighlight("go", "one\ntwo", []int{1, 1}) })
	})
}

func TestCodeKeepsIndentation(t *testing.T) {
	tt := ui.NewTester(padded(func() {
		LineHighlight("go", "func f() {\n\treturn\n}", nil)
	}), 500, 300)
	settles(t, tt, "indent")
	if !tt.HasText("    return") {
		t.Errorf("tab not shown as spaces: %q", tt.Texts())
	}
}

func TestAnnotated(t *testing.T) {
	notes := []Note{{Line: 2, Text: "This runs first."}, {Line: 3, Text: "Then this."}}
	tt := ui.NewTester(padded(func() { Annotated("go", "one\ntwo\nthree", notes) }), 500, 400)
	settles(t, tt, "annotated")
	code, note := find(t, tt, "two"), find(t, tt, "This runs first.")
	if note.X <= code.X+code.W || note.Y > code.Y+code.H || note.Y+note.H < code.Y {
		t.Errorf("note not beside its line: note %v line %v", note, code)
	}
	panics(t, "unsorted notes", func() {
		render(func() {
			Annotated("go", "one\ntwo", []Note{{Line: 2, Text: "a"}, {Line: 1, Text: "b"}})
		})
	})
	panics(t, "empty note", func() {
		render(func() { Annotated("go", "one", []Note{{Line: 1}}) })
	})
}

func TestStackTrace(t *testing.T) {
	list := []StackFrame{
		{Func: "main.(*Server).handle", File: "server.go", Line: 42, App: true},
		{Func: "net/http.HandlerFunc.ServeHTTP", File: "server.go", Line: 2136},
		{Func: "net/http.(*conn).serve", File: "server.go", Line: 2009},
	}
	open := false
	tt := ui.NewTester(padded(func() {
		StackTrace("panic: nil map", list, &open, StackTraceOptions{})
	}), 500, 400)
	settles(t, tt, "trace")
	if !tt.HasText("panic: nil map") || !tt.HasText("(*Server).handle") || !tt.HasText("Show 2 library frames") || tt.HasText("(*conn).serve") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Show 2 library frames")
	if !open || !tt.HasText("(*conn).serve") || !tt.HasText("Hide library frames") {
		t.Fatalf("open %v texts %q", open, tt.Texts())
	}
	cues(t, before, sound.Toggle)
	click(t, tt, "Hide library frames")
	settles(t, tt, "trace")
	if open || tt.HasText("(*conn).serve") {
		t.Errorf("open %v texts %q", open, tt.Texts())
	}
	lib := []StackFrame{{Func: "runtime.goexit", File: "asm.s", Line: 1}, {Func: "runtime.main", File: "proc.go", Line: 9}}
	closed := false
	only := ui.NewTester(padded(func() { StackTrace("fatal", lib, &closed, StackTraceOptions{}) }), 500, 300)
	settles(t, only, "library trace")
	if !only.HasText("goexit") || only.HasText("proc.go:9") || !only.HasText("Show 1 library frames") {
		t.Errorf("library-only texts %q", only.Texts())
	}
	panics(t, "bad frame", func() {
		render(func() { StackTrace("x", []StackFrame{{Func: "f"}}, &open, StackTraceOptions{}) })
	})
}

func TestSplitFunc(t *testing.T) {
	for in, want := range map[string][2]string{
		"net/http.(*conn).serve": {"net/http.", "(*conn).serve"},
		"main.main":              {"main.", "main"},
		"goexit":                 {"", "goexit"},
	} {
		if pkg, name := splitFunc(in); pkg != want[0] || name != want[1] {
			t.Errorf("%q split %q %q", in, pkg, name)
		}
	}
}

func TestErrorOverlay(t *testing.T) {
	// 打开才入场：1.0 首次装配不走 Enter（父容器此前没布局过），得让它真的「出现」一次。
	open := false
	tt := ui.NewTester(padded(func() {
		ErrorOverlay("Build failed", "main.go:12:5: undefined: deck\n\tdeck.Ship()", &open, ErrorOverlayOptions{}, func() {
			ui.Text("editor content")
		})
	}), 500, 300)
	tt.Frame()
	if tt.HasText("Build failed") {
		t.Fatal("overlay shown while closed")
	}
	open = true
	// live 每 50ms 把宿主的写入搬进信号，等它一拍再比画面。
	tt.Advance(60 * time.Millisecond)
	if !moves(tt, 200*time.Millisecond) {
		t.Error("panel does not slide down")
	}
	settles(t, tt, "overlay")
	if !tt.HasText("Build failed") || !tt.HasText("editor content") || !tt.HasText("    deck.Ship()") {
		t.Fatalf("texts %q", tt.Texts())
	}
	panel, detail := find(t, tt, "Build failed"), find(t, tt, "    deck.Ship()")
	if detail.Y+detail.H > 300 || detail.Y < panel.Y {
		t.Errorf("detail outside the box: %v", detail)
	}
	before := baseline()
	click(t, tt, "Close")
	if open {
		t.Fatalf("open %v", open)
	}
	cues(t, before, sound.Close)
	panics(t, "nil content", func() {
		render(func() { ErrorOverlay("x", "", &open, ErrorOverlayOptions{}, nil) })
	})
}

func TestGutter(t *testing.T) {
	breakpoints := []int{}
	tt := ui.NewTester(padded(func() {
		Gutter("go", "a := 1\nb := 2\nc := a + b\nprint(c)\nreturn", &breakpoints, GutterOptions{})
	}), 400, 300)
	settles(t, tt, "gutter")
	if !tt.HasText("c := a + b") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Breakpoint on line 2")
	if len(breakpoints) != 1 || breakpoints[0] != 2 {
		t.Fatalf("breakpoints %v", breakpoints)
	}
	click(t, tt, "Breakpoint on line 2")
	if len(breakpoints) != 0 {
		t.Errorf("breakpoints %v", breakpoints)
	}
	cues(t, before, sound.Toggle, sound.Toggle)
	panics(t, "no code", func() { render(func() { Gutter("go", "", &breakpoints, GutterOptions{}) }) })
	panics(t, "out of range", func() {
		b := []int{9}
		render(func() { Gutter("go", "a\nb", &b, GutterOptions{}) })
	})
}

func TestDebugBar(t *testing.T) {
	running := false
	tt := ui.NewTester(padded(func() {
		DebugBar(running, DebugBarOptions{})
	}), 500, 200)
	settles(t, tt, "debug bar")
	if !tt.HasText("Paused") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Continue")
	click(t, tt, "Stop")
	cues(t, before, sound.Tap, sound.Tap)
	running = true
	rebuilt(tt)
	if !tt.HasText("Running") || !moves(tt, 600*time.Millisecond) {
		t.Errorf("running pill still: %q", tt.Texts())
	}
	again := baseline()
	click(t, tt, "Continue")
	click(t, tt, "Stop")
	// 运行中 Continue 是禁用的，只该响 Stop 这一声。
	cues(t, again, sound.Tap)
}

func TestVariables(t *testing.T) {
	vars := []Variable{
		{Name: "cfg", Type: "Config", Value: "{…}", Children: []Variable{{Name: "port", Type: "int", Value: "8080"}}},
		{Name: "ready", Type: "bool", Value: "true"},
	}
	tt := ui.NewTester(padded(func() {
		Variables("Locals", vars)
	}), 500, 300)
	settles(t, tt, "variables")
	if !tt.HasText("Locals") || !tt.HasText("port") || !tt.HasText("8080") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "cfg")
	settles(t, tt, "variables")
	if tt.HasText("port") {
		t.Fatalf("texts %q", tt.Texts())
	}
	cues(t, before, sound.Toggle)
	click(t, tt, "cfg")
	if !tt.HasText("port") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "empty name", func() {
		render(func() { Variables("x", []Variable{{Name: ""}}) })
	})
	panics(t, "twin names", func() {
		render(func() { Variables("x", []Variable{{Name: "a"}, {Name: "a"}}) })
	})
}

func TestValueInk(t *testing.T) {
	th := ui.LightTheme()
	for v, want := range map[string]s.Color{`"hi"`: th.Success, "true": th.Warning, "nil": th.Warning, "-3.5": th.Accent, "Config{}": th.Text} {
		if got := valueInk(th, v); got != want {
			t.Errorf("%q ink %v, want %v", v, got, want)
		}
	}
}

func TestWatches(t *testing.T) {
	watches := []Watch{{Expr: "len(deck)", Value: "12"}}
	tt := ui.NewTester(padded(func() {
		Watches("Watch", &watches, WatchesOptions{})
	}), 500, 400)
	settles(t, tt, "watches")
	before := baseline()
	click(t, tt, "Watch an expression")
	tt.Type("x + 1")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(watches) != 2 || watches[1].Expr != "x + 1" {
		t.Fatalf("watches %v", watches)
	}
	if !tt.HasText("x + 1") || !tt.HasText("not available") {
		t.Errorf("texts %q", tt.Texts())
	}
	cues(t, before, sound.Pop)
	click(t, tt, "Watch an expression")
	tt.Type("x + 1")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(watches) != 2 {
		t.Errorf("duplicate added: %v", watches)
	}
	cues(t, before, sound.Pop)
	click(t, tt, "Remove len(deck)")
	settles(t, tt, "watches")
	click(t, tt, "Remove x + 1")
	settles(t, tt, "watches")
	if len(watches) != 0 || !tt.HasText("No expressions watched") {
		t.Errorf("watches %v texts %q", watches, tt.Texts())
	}
	cues(t, before, sound.Pop, sound.Pop, sound.Pop)
	panics(t, "empty expr", func() {
		w := []Watch{{Expr: ""}}
		render(func() { Watches("x", &w, WatchesOptions{}) })
	})
}

func TestCallStack(t *testing.T) {
	list := []StackFrame{
		{Func: "main.(*Server).handle", File: "server.go", Line: 42, App: true},
		{Func: "net/http.(*conn).serve", File: "server.go", Line: 2009},
	}
	current := 0
	tt := ui.NewTester(padded(func() {
		CallStack("Call stack", list, &current)
	}), 500, 300)
	settles(t, tt, "stack")
	if !tt.HasText("Call stack") || !tt.HasText("net/http.") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "net/http.(*conn).serve")
	if current != 1 {
		t.Fatalf("current %d", current)
	}
	cues(t, before, sound.Select)
	panics(t, "bad current", func() {
		n := 5
		render(func() { CallStack("x", list, &n) })
	})
}

func TestProblems(t *testing.T) {
	problems := []Problem{
		{Severity: ProbError, File: "main.go", Line: 12, Message: "undefined: deck"},
		{Severity: ProbWarning, File: "main.go", Line: 30, Message: "unused variable"},
		{Severity: ProbWarning, File: "util.go", Line: 4, Message: "missing return"},
	}
	selected := -1
	tt := ui.NewTester(padded(func() {
		Problems("Problems", problems, &selected, ProblemsOptions{})
	}), 500, 400)
	settles(t, tt, "problems")
	if !tt.HasText("util.go") || !tt.HasText("undefined: deck") || !tt.HasText("Ln 30") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "missing return")
	if selected != 2 {
		t.Fatalf("selected %d", selected)
	}
	cues(t, before, sound.Select)
	panics(t, "zero line", func() {
		render(func() {
			Problems("x", []Problem{{Severity: ProbError, File: "f", Message: "m"}}, &selected, ProblemsOptions{})
		})
	})
}

func TestOutline(t *testing.T) {
	symbols := []Symbol{
		{Kind: SymFunc, Name: "Serve", Line: 20},
		{Kind: SymType, Name: "Config", Line: 3},
		{Kind: SymVar, Name: "cache", Line: 41},
	}
	selected := -1
	tt := ui.NewTester(padded(func() {
		Outline("Outline", symbols, &selected, OutlineOptions{})
	}), 500, 300)
	settles(t, tt, "outline")
	if !tt.HasText("Types") || !tt.HasText("Functions") || tt.HasText("Constants") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if find(t, tt, "Config").Y > find(t, tt, "Serve").Y {
		t.Error("types do not lead")
	}
	before := baseline()
	click(t, tt, "Serve")
	if selected != 0 {
		t.Fatalf("selected %d", selected)
	}
	cues(t, before, sound.Select)
	panics(t, "unknown kind", func() {
		render(func() {
			Outline("x", []Symbol{{Kind: 9, Name: "a", Line: 1}}, &selected, OutlineOptions{})
		})
	})
}

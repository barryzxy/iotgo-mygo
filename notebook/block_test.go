package notebook

import (
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// 行号槽那一次点击要弹出这一块的菜单，而「上移这块」得真的把顺序换了。要紧的是它只留
// 一笔撤销：人按了一次，Ctrl+Z 就该回到他按之前那一句，而不是退三步。
func TestNoteBlockMenuMovesBlockUp(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "要换顺序的一篇", now)
	lib = noteTestBody(lib, one.ID, "第一段\n\n第二段\n\n第三段\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	orig := d.state.Buffer.String()
	// 盘上那一版中间可能隔着好几个帧，所以从块行号本身拿：第三段在第四行（从 0 起）。
	block, ok := notes.BlockAt(nw.blocks, 4)
	if !ok || block.First != 4 {
		t.Fatalf("the third block is not where the test thinks it is: %+v", nw.blocks)
	}
	d.state.OnGutterClick(4)
	tt.Frame()
	if err := tt.Click("Move Block Up"); err != nil {
		t.Fatalf("the block menu has no way to move it up: %v", err)
	}
	tt.Frame()

	moved := d.state.Buffer.String()
	// 整块越过去，而不是与中间那个空行对调（后者是 editor.MoveLinesUp 的语义）。
	if !strings.Contains(moved, "第一段\n\n第三段") {
		t.Fatalf("the block did not move up: %q", moved)
	}
	d.state.Run(editor.Undo)
	if got := d.state.Buffer.String(); got != orig {
		t.Errorf("one undo did not put the text back: %q", got)
	}
}

// 一行开头只有一个「/」时要弹出那一排插入菜单，选了「代码块」要插出围栏并把斜杠本身吃掉。
// 吃不吃是关键：ShowCompletions 给的位置就是那一个「/」，插进去的是替换而不是追加，留下来
// 就得到 "/```"，而那是人还得自己删的东西。
func TestNoteSlashMenuInsertsCodeFence(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "斜杠插入", now)
	lib = noteTestBody(lib, one.ID, "一句话\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	d.state.GoTo(editor.Pos{Line: 0, Col: 0})
	// 工具条上本来就有一颗「代码块」，菜单开起来才是两颗：先数着原来那一个，再按位置
	// 点下面那一颗——直接按名字点会撞上工具条，测的就不是这一路了。
	alone := counted(tt, "Code Block")
	// 真的打这一下，而不是直接调 noteSlashAsk：内核只为「一个词的字符」请求补全，斜杠不在
	// 其列，那一排全靠 OnInput 自己接（上一批就是这么漏的：直接调能过，真打字不出）。
	tt.Type("/")
	tt.Frame()
	if counted(tt, "Code Block") <= alone {
		t.Fatal("typing a slash at the start of a line did not open the menu")
	}
	// 接着打过滤串：这一条同时证明斜杠被算进了过滤串——只比对 Label 的话 "/co" 一个都不
	// 命中，内核会把整排收起（shown=false），看上去就像菜单又不出。
	tt.Type("co")
	tt.Frame()
	if counted(tt, "Code Block") <= alone {
		t.Fatalf("filtering on %q left no code block row", d.state.Buffer.String())
	}
	if !clickedBelow(tt, "Code Block") {
		t.Fatal("the opened menu has no clickable code block row")
	}
	tt.Frame()

	text := d.state.Buffer.String()
	if !strings.Contains(text, "```") {
		t.Fatalf("the menu inserted no fence: %q", text)
	}
	if strings.Contains(text, "/") {
		t.Errorf("the slash is still in the text: %q", text)
	}
	if !strings.Contains(text, "一句话") {
		t.Errorf("the words already there did not survive the insert: %q", text)
	}
}

// 一句中途的「/」不算插入菜单：URL、除法与分数都会用到它，在它们中间弹一排东西是拿别人
// 正在打的字当自己的快捷键。
func TestNoteSlashMenuStaysMidLine(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "句子里的斜杠", now)
	lib = noteTestBody(lib, one.ID, "字数/页数")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	alone := counted(tt, "Code Block")
	nw.noteSlashAsk(d.state, editor.CompletionRequest{Offset: 2})
	tt.Frame()

	if counted(tt, "Code Block") != alone {
		t.Errorf("the menu opened in the middle of a line")
	}
	if got := d.state.Buffer.String(); got != "字数/页数" {
		t.Errorf("the text was rewritten by a menu that should not have opened: %q", got)
	}
}

// 上一次退出时没存下来的那一版：进了这一篇就要看见「接回」，按下去 buffer 得真的是那一版，
// 而且接错了能一笔撑回来（它走 Edit 而不是 Reset，说的就是这一件事）。
func TestNoteRestoreDraftRejoins(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "有草稿的一篇", now)
	lib = noteTestBody(lib, one.ID, "盘上存的那一版\n")
	openNoteStore(t, a, lib)
	// 名单要在第一次画之前挂上：noteDraftOf 建草稿那一次才从 a.noteRestores 取走那一份，
	// 取过一次就没了（一个提问只答一次）。
	a.noteRestores = map[string]notes.DraftRecord{
		one.ID: {Text: "上次没存下来的字", UpdatedAt: now.Add(-3 * time.Minute), Window: testAppName},
	}

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	if d == nil || d.restore == "" {
		t.Fatal("the draft did not pick up the text kept from the last run")
	}
	if err := tt.Click("Rejoin"); err != nil {
		t.Fatalf("the window offers no way to rejoin it: %v", err)
	}
	tt.Frame()

	if got := d.state.Buffer.String(); got != "上次没存下来的字" {
		t.Errorf("buffer = %q after rejoining, want the kept text", got)
	}
	if d.restore != "" {
		t.Errorf("the question is still on screen after it was answered: %q", d.restore)
	}
	d.state.Run(editor.Undo)
	if got := d.state.Buffer.String(); got != "盘上存的那一版\n" {
		t.Errorf("one undo did not put the saved version back: %q", got)
	}
}

// 块菜单里的增删列要真的改到列上，而删不动的那一项不该露面：只剩两列时再删一列就剩一列，
// 那不叫表。测试从行号槽点开菜单（人就是这么用的），数第一行有几根竖线看列数。
func TestNoteBlockMenuTableColumns(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "三列表", now)
	lib = noteTestBody(lib, one.ID, "| 名字 | 地址 | 值 |\n| --- | --- | --- |\n| 温度 | 40001 | 23 |\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	pipes := func() int {
		return strings.Count(strings.Split(d.state.Buffer.String(), "\n")[0], "|")
	}
	if got := pipes(); got != 4 {
		t.Fatalf("the test table does not have three columns: %q", d.state.Buffer.String())
	}
	d.state.OnGutterClick(0)
	tt.Frame()
	if err := tt.Click("Add Column Right"); err != nil {
		t.Fatalf("the block menu of a table has no way to add a column: %v", err)
	}
	tt.Frame()
	if got := pipes(); got != 5 {
		t.Fatalf("adding a column left %d bars, want 5: %q", got, d.state.Buffer.String())
	}
	// 光标此刻落在新列的表头那一格，再点「删掉这一列」删的正是它。
	d.state.OnGutterClick(0)
	tt.Frame()
	if err := tt.Click("Delete Column"); err != nil {
		t.Fatalf("a table of four columns offers no way to delete one: %v", err)
	}
	tt.Frame()
	if got := pipes(); got != 4 {
		t.Fatalf("deleting a column left %d bars, want 4: %q", got, d.state.Buffer.String())
	}
	// 再删一次就只剩两列：那一列里就不该再有「删掉这一列」。
	d.state.OnGutterClick(0)
	tt.Frame()
	if err := tt.Click("Delete Column"); err != nil {
		t.Fatalf("a three-column table refused to shrink: %v", err)
	}
	tt.Frame()
	if got := pipes(); got != 3 {
		t.Fatalf("shrinking to two columns left %d bars: %q", got, d.state.Buffer.String())
	}
	d.state.OnGutterClick(0)
	tt.Frame()
	if counted(tt, "Delete Column") != 0 {
		t.Errorf("a two-column table still offers to delete a column: %q", d.state.Buffer.String())
	}
}

// 表外那一下 Tab 还得是内核的缩进：跳格只在光标确实落在一张表里时才接管，否则在列表里
// 缩进、在代码块里对齐都会一起失灵。
func TestNoteTabOutsideTableStillIndents(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "普通一段", now)
	lib = noteTestBody(lib, one.ID, "一句话\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	d.state.Select(0, 0)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()

	got := d.state.Buffer.String()
	if got == "一句话\n" {
		t.Fatal("Tab outside a table did nothing at all")
	}
	if !strings.Contains(got, "一句话") {
		t.Errorf("the Tab that should only indent ate the text: %q", got)
	}
}

// 斜杠菜单开着时那一下 Tab 仍归「收下这一项」：跳格那条只在不是斜杠行的地方接管。这一
// 条是那一判据存在的理由——两条都靠 Tab，谁先抢到手就看这一帧。
func TestNoteSlashTabAcceptsTheFilteredItem(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "斜杠按 Tab", now)
	lib = noteTestBody(lib, one.ID, "一句话\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	d.state.GoTo(editor.Pos{Line: 0, Col: 0})
	tt.Frame()
	// 工具条上本来就有一颗「代码块」，先数着原来那一个（与上面那一个测试一样）。
	alone := counted(tt, "Code Block")
	// 一个字符一个字符地打：一次 Type 会把整串当成一个 InputText 事件交过来，那一下「/」
	// 就不再是「/」，OnInput 那一路根本记不下斜杠（与上头那一个测试同一条时序）。
	tt.Type("/")
	tt.Frame()
	tt.Type("co")
	tt.Frame()
	if counted(tt, "Code Block") <= alone {
		t.Fatal("filtering on \"/co\" left no code block row")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()

	got := d.state.Buffer.String()
	if !strings.Contains(got, "```") {
		t.Fatalf("Tab did not accept the filtered item: %q", got)
	}
	if strings.Contains(got, "/co") {
		t.Errorf("the filter string survived the accept: %q", got)
	}
}

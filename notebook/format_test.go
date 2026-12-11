package notebook

import (
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// 正文上面那一排：格式与命令合成了一条，二十来颗摆在窄窗口里一定摸不到右边那几个，所以那
// 一条自己横向可滚——滚得动与被裁掉在屏幕上看上去一模一样，而后者看上去像没这功能。
// 包上去的标记要能再按一次拆回来。
func TestNoteFormatToolBar(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "格式工具条", now)
	lib = noteTestBody(lib, one.ID, "一句话")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	for _, name := range []string{
		"Insert", "Plain Text", "Undo", "Redo",
		"Bold", "Italic", "Underline", "Strikethrough",
		"Highlight", "Inline Code", "Superscript", "Subscript",
		"Clear Formatting", "Bulleted List", "Numbered List", "Task List",
		"Quote", "Indent", "Outdent", "Link", "Image", "Table",
		"Code Block", "Formula",
	} {
		if counted(tt, name) == 0 {
			t.Errorf("that row has no %q", name)
		}
	}
	// 滚到末尾那一句要真能滚：MaxX 为零就是这一串没撑出宽度，右边那几颗被裁在容器外，
	// 而上一批就坏在这一条上（那两颗插图按钮跑到了窗口外）。
	if nw.toolsScroll.MaxX() <= 0 {
		t.Fatalf("that row stopped scrolling: MaxX = %v", nw.toolsScroll.MaxX())
	}
	nw.toolsScroll.ScrollTo(nw.toolsScroll.MaxX(), nw.toolsScroll.Y())
	tt.Frame()
	if info, ok := tt.AccessNamed("Formula"); !ok || info.Offscreen {
		t.Fatalf("scrolling to the end did not bring the last button in: %+v", info)
	}

	// 包一次再包一次：第二下该回到原样，而不是又套一层。
	d.state.Select(0, len("一句话"))
	nw.noteWrap(d.state, "**", "**")
	if got := d.state.Buffer.String(); got != "**一句话**" {
		t.Fatalf("wrapping gave %q", got)
	}
	nw.noteWrap(d.state, "**", "**")
	if got := d.state.Buffer.String(); got != "一句话" {
		t.Fatalf("wrapping it again gave %q, want the text back", got)
	}
	// 标题那一列与块菜单同一个算法：行首多出的就是那几枚 #。
	d.state.GoTo(editor.Pos{Line: 0, Col: 0})
	nw.noteTurnBlockAt(d.state, notes.BlockHeading, 2)
	if got := d.state.Buffer.String(); !strings.HasPrefix(got, "## ") {
		t.Fatalf("turning the block gave %q, want it to start with a level-two heading", got)
	}
	// 上面那几下格式编辑各自推了一格 rev，视图要等下一帧才重装配上屏：不推这一帧，
	// 工具条那一排还是刚被换掉、尚未排版的零尺寸节点，点哪一颗都说「没有大小」。
	tt.Frame()
	// 工具条上那一颗代码块：滚到末尾之后点得着、也真能插出围栏。
	if err := tt.Click("Code Block"); err != nil {
		t.Fatalf("the code block button is not reachable: %v", err)
	}
	tt.Frame()
	if !strings.Contains(d.state.Buffer.String(), "```") {
		t.Errorf("the toolbar button inserted no fence: %q", d.state.Buffer.String())
	}
}

// 「插入」那一列要真能开：它的触发不是按钮而是一颗自绘的行，点在文字上时也得开得了
// （大纲那一行就坏在这一条上：行没画底色就没有自己的命中面）。
func TestNoteFormatInsertMenuOpens(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "插入一列", now)
	lib = noteTestBody(lib, one.ID, "一句话\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	if err := tt.Click("Insert"); err != nil {
		t.Fatalf("the insert trigger cannot be reached: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Divider"); err != nil {
		t.Fatalf("clicking the insert trigger opened no menu: %v", err)
	}
	tt.Frame()
	if !strings.Contains(d.state.Buffer.String(), "---") {
		t.Errorf("picking the divider inserted nothing: %q", d.state.Buffer.String())
	}
}

// 「标题」那一列点的是一行、改的是一块。库的菜单只报一个下标，而这里的下标正好就是
// 级数（第 0 行是正文），所以按下「Heading 3」要看到行首换成三枚 #，而不是别级的。
func TestNoteHeadingMenuTurnsTheBlockToItsRow(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "标题一列", now)
	lib = noteTestBody(lib, one.ID, "## 一句话\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	d.state.GoTo(editor.Pos{Line: 0, Col: 0})
	tt.Frame()
	// 触发那颗的名字就是块现在的级，所以先按它才数得到菜单里那七行。
	if err := tt.Click("Heading 2"); err != nil {
		t.Fatalf("the heading trigger is not reachable: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Heading 3"); err != nil {
		t.Fatalf("the heading rows are not reachable: %v", err)
	}
	tt.Frame()
	if got := d.state.Buffer.String(); !strings.HasPrefix(got, "### ") {
		t.Fatalf("the row left %q, wanted a level-three heading", got)
	}
}

// 左边那一列折起来时，它顶上那两排不搬到窗口顶上：那几颗说的全是「在这一棵里看哪一篇」，
// 那一列没了它们就跟着没了；把同一批按钮换个地方再画一遍，人就先去找哪一份是能按的。
// 折起来后唯一得活下来的开关在标题那一行——它要是也跟着不画，目录就只折得出去、回不来。
func TestNoteFoldedBandStaysInTheSidebar(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "正在看的一篇", now)
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 1200, 600)
	tt.Frame()

	if info, ok := tt.AccessNamed("New Note"); !ok || info.Bounds.X > noteTreeWidth {
		t.Fatalf("the list's own row is not inside that column: %+v", info)
	}
	if err := tt.Click("Hide Folder List"); err != nil {
		t.Fatalf("the fold button is not reachable: %v", err)
	}
	tt.Frame()

	for _, name := range []string{"New Note", "Export"} {
		if n := counted(tt, name); n != 0 {
			t.Errorf("folding the list promoted %q to the window top: %d elements", name, n)
		}
	}
	info, ok := tt.AccessNamed("Show Folder List")
	if !ok || info.Bounds.X > noteTreeWidth {
		t.Fatalf("the fold button did not stay reachable on the title row: %+v", info)
	}
	if err := tt.Click("Show Folder List"); err != nil {
		t.Fatalf("the unfold button is not reachable: %v", err)
	}
	tt.Frame()
	if counted(tt, "New Note") == 0 {
		t.Errorf("the list's row did not come back with the column")
	}
}

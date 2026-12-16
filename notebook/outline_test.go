package notebook

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// 在编辑器里写下一行标题，大纲得当场把它列出来。以前大纲与正文同挂在推 rev 的那一块里，
// 而打字只动编辑器的 buffer、没人推那一格，于是新写的「一级/二级目录」要切一次三态
// （切三态会推 rev）才出现在列上。
func TestNoteOutlineListsAHeadingTypedNow(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "边写边看大纲", now)
	lib = noteTestBody(lib, one.ID, "# 第一题\n\n正文\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	if d == nil {
		t.Fatal("the note has no draft to type in")
	}
	// 像人那样写在末尾：光标得先送过去，Type 打的是光标处。
	d.state.GoTo(editor.Pos{Line: 3, Col: 0})
	tt.Frame()
	tt.Type("\n## 第二题")
	tt.Frame()
	if _, ok := outlineRowInfo(tt, "第二题"); !ok {
		t.Errorf("a heading typed into the text is missing from the outline; buffer %q", d.state.Buffer.String())
	}
}

// 高亮说「编辑那一态跟光标走」，那就得真的跟：用方向键把光标移到下一节那一行，亮的那条
// 要跟着换。以前只有推 rev 的手势（点大纲、切三态）才重装这一列，键盘走光标时列停在旧的那条。
func TestNoteOutlineLightsTheRowTheCaretReaches(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "用好几个标题的一篇", now)
	lib = noteTestBody(lib, one.ID, "# 第一题\n\n## 第二题\n\n正文\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	if !outlineChecked(tt, "第一题") {
		t.Fatal("光标在一级标题那一行，那一条却没亮")
	}
	// 两下向下键把光标从一级标题送到「## 第二题」那一行（中间隔一个空行）。
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if got := d.state.CursorPos().Line; got != 2 {
		t.Fatalf("光标停在第 %d 行，没到二级标题那一行，下面那句断言就是在测另一件事", got)
	}
	if !outlineChecked(tt, "第二题") {
		t.Error("光标走到二级标题那一行，亮着的还是上一条")
	}
}

// 大纲那一行按下要把光标送到那一个标题那一行。只算行号不够：得真的让编辑器动起来，否则
// 那一列只是一张看着爽的目录。
func TestNoteOutlineClickJumpsToHeading(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "有大纲的一篇", now)
	lib = noteTestBody(lib, one.ID, "# 第一题\n\n正文\n\n## 第二题\n\n更多正文\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	if d == nil {
		t.Fatal("the note has no draft to move the cursor in")
	}
	if err := tt.Click("第二题"); err != nil {
		t.Fatalf("the outline does not list that heading as a row: %v", err)
	}
	tt.Frame()
	if got := d.state.CursorPos().Line; got != 4 {
		t.Errorf("cursor line = %d after jumping, want 4 (the line of that heading)", got)
	}
}

// 上一版把标题文字画在了按钮外面，于是那一行只剩六 DIP 的内边距可点：照着无障碍名点还能
// 点中那颗窄条，人按在看得见的文字上却什么也不发生——看上去就是「大纲不许点」。所以这里
// 量行高，再按坐标点进那张脸的下半边。
func TestNoteOutlineRowFaceIsClickable(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "有大纲的一篇", now)
	lib = noteTestBody(lib, one.ID, "# 第一题\n\n正文\n\n## 第二题\n\n更多正文\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	var row ui.AccessInfo
	found := false
	for _, info := range tt.AccessAll() {
		if info.Name == "第二题" && info.Bounds.H > row.Bounds.H {
			row, found = info, true
		}
	}
	if !found {
		t.Fatal("the outline does not list that heading")
	}
	if row.Bounds.H < 18 {
		t.Errorf("the heading row is %.1f DIP tall, want the whole line clickable", row.Bounds.H)
	}
	tt.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H - 3})
	tt.Frame()
	if got := a.noteDrafts[one.ID].state.CursorPos().Line; got != 4 {
		t.Errorf("cursor line = %d after clicking the low side of the row, want 4", got)
	}
}

// 折叠只管这一列的画法：收起来的是那一节的子孙，同级的下一节照旧列着，光标一步也不动——
// 想收目录的人并不想把阅读位置也送走。
func TestNoteOutlineFoldHidesSubtreeNotTheCursor(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "有好几层的一篇", now)
	lib = noteTestBody(lib, one.ID, "# 第一题\n\n## 第二题\n\n### 第三题\n\n## 第四题\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	// 最靠下的那枚三角属于「第二题」（第一题那枚在它上面），叶子没有三角。
	if !clickedBelow(tt, "Collapse this section") {
		t.Fatal("the outline has no fold on that heading")
	}
	tt.Frame()
	if n := counted(tt, "第三题"); n != 0 {
		t.Errorf("the folded subtree still lists 第三题 (%d times)", n)
	}
	if n := counted(tt, "第四题"); n != 1 {
		t.Errorf("a sibling after the folded section is listed %d times, want once", n)
	}
	if got := a.noteDrafts[one.ID].state.CursorPos().Line; got != 0 {
		t.Errorf("cursor line = %d after folding, want 0: 折叠不该跳行", got)
	}
	// 再按一次（这一回它自称「展开」）：被收的那些要原样回来。
	if !clickedBelow(tt, "Expand this section") {
		t.Fatal("the folded row lost its way to expand again")
	}
	tt.Frame()
	if n := counted(tt, "第三题"); n != 1 {
		t.Errorf("after expanding, 第三题 is listed %d times, want once", n)
	}
}

// 点到哪一级就亮哪一级：光标落在三级标题那一行，亮的是那一条，不是它上面的二级——否则这一列
// 只是在告诉人「你大概在某个大标题底下」，跳过去的意义就没了。
func TestNoteOutlineHighlightsTheClickedLevel(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "有好几层的一篇", now)
	lib = noteTestBody(lib, one.ID, "# 第一题\n\n## 第二题\n\n### 第三题\n\n更多正文\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	if !clickedOutlineRow(tt, "第三题") {
		t.Fatal("the outline does not list that heading")
	}
	tt.Frame()
	if !outlineChecked(tt, "第三题") {
		t.Error("the row clicked is not marked current")
	}
	if outlineChecked(tt, "第二题") || outlineChecked(tt, "第一题") {
		t.Error("an ancestor is marked current as well: 高亮只该停在点中的那一级")
	}
}

// 纯阅读那一态没有光标可跟（正文滚到锚点之后不回读位置），高亮只能认最后点中的那一条；
// 不记这一笔，点哪一条都不亮，那一列看着就像坏了。
func TestNoteOutlinePreviewKeepsTheClickedRowLit(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "有好几层的一篇", now)
	lib = noteTestBody(lib, one.ID, "# 第一题\n\n## 第二题\n\n### 第三题\n\n更多正文\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID, Mode: noteModePreview})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()
	for _, name := range []string{"第一题", "第二题", "第三题"} {
		if outlineChecked(tt, name) {
			t.Errorf("%s is lit before anything was clicked", name)
		}
	}

	if !clickedOutlineRow(tt, "第二题") {
		t.Fatal("the outline does not list that heading")
	}
	tt.Frame()
	if !outlineChecked(tt, "第二题") {
		t.Error("the row clicked is not lit in the reading mode")
	}
	if outlineChecked(tt, "第三题") {
		t.Error("a row below the one clicked lit up too")
	}
	// 换一篇再回来：上一篇的点记不该跟着过来，否则这一篇一上来就有一条莫名的亮着。
	lib, two := notes.NewNote(lib, "", now)
	lib = notes.SetTitle(lib, two.ID, "另一篇", now)
	openNoteStore(t, a, lib)
	// 程序化换篇也要推一格 rev：1.0 的视图不重装配，不推的话画的还是上一篇。
	nw.view.Selected = two.ID
	a.redraw()
	tt.Frame()
	nw.view.Selected = one.ID
	a.redraw()
	tt.Frame()
	if outlineChecked(tt, "第二题") {
		t.Error("the mark from the previous note carried over")
	}
}

// 高亮认的是哪一条，交给纯函数算：编辑那一态跟光标（含停在两节之间的正文里算上一节），
// 阅读那一态认点中的那一条，没点过就谁也不亮。
func TestNoteOutlineCurrentPicksTheRightRow(t *testing.T) {
	list := notes.OutlineTree(notes.Outline("# 甲\n\n## 乙\n\n### 丙\n\n正文\n\n## 丁\n"))
	if len(list) != 4 {
		t.Fatalf("tree = %+v, want four rows", list)
	}
	// 行号：甲 0、乙 2、丙 4、丁 8。
	for _, tc := range []struct {
		line, want int
		why        string
	}{
		{0, 0, "光标在一级标题那一行"},
		{4, 2, "光标在三级标题那一行：亮的是那一条，不是它上面的二级"},
		{6, 2, "光标在丙与丁之间的正文里：算上一节"},
		{8, 3, "光标在二级标题丁那一行"},
	} {
		if got := noteOutlineCurrent(list, noteModeEdit, tc.line, ""); got != tc.want {
			t.Errorf("cursor line %d (%s): current = %d, want %d", tc.line, tc.why, got, tc.want)
		}
	}
	if got := noteOutlineCurrent(list, noteModePreview, 8, list[1].Path); got != 1 {
		t.Errorf("the reading mode lit row %d, want the one clicked (1)", got)
	}
	if got := noteOutlineCurrent(list, noteModePreview, 8, ""); got != -1 {
		t.Errorf("nothing clicked yet, but row %d is lit", got)
	}
}

// 祖先那几行只是提一点亮度，判错就会把哥哥当父亲亮起来：Path 是一段段「/slug#同级序号」
// 串起来的，纯字符串前缀相等并不等于父子。
func TestNoteOutlineAncestorFollowsPathSegments(t *testing.T) {
	list := notes.OutlineTree(notes.Outline("# 甲\n\n## 乙\n\n### 丙\n\n正文\n\n## 丁\n"))
	chain := list[2].Path // 停在最深的那一节（丙）
	for _, tc := range []struct {
		row  int
		want bool
		why  string
	}{
		{0, true, "甲是丙的一级父"},
		{1, true, "乙是丙的直接父"},
		{2, false, "丙是自己，不算祖先"},
		{3, false, "丁是乙的兄弟，与丙那条链无关"},
	} {
		if got := noteOutlineIsAncestor(list[tc.row].Path, chain); got != tc.want {
			t.Errorf("%s: ancestor = %v, want %v", tc.why, got, tc.want)
		}
	}
	// 谁也不亮的时候（还没点过、光标又在文首之前）整条链都得是 false，不然第一行白白亮着。
	for _, one := range list {
		if noteOutlineIsAncestor(one.Path, "") {
			t.Errorf("no current row, but %v is marked as an ancestor", one.Path)
		}
	}
	// 连着十一位同名兄弟：Path 分别是 /甲#0 … /甲#10，前者是后者的字符串前缀，却不是它的父级。
	body := ""
	for i := 0; i < 11; i++ {
		body += "# 甲\n\n"
	}
	sibs := notes.OutlineTree(notes.Outline(body))
	if len(sibs) != 11 {
		t.Fatalf("同名兄弟 = %d 条, want 11", len(sibs))
	}
	if noteOutlineIsAncestor(sibs[1].Path, sibs[10].Path) {
		t.Errorf("%v 被当成 %v 的祖先：同级序号补零前它们只是字符串前缀", sibs[1].Path, sibs[10].Path)
	}
}

package notebook

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
)

// 改哪一层、删哪一层是「这一行」的事，所以它们在树的右键菜单里，不在顶上那一排：顶上那
// 两颗只在选中某层时才画出来，而选中会被上下键与别的窗口顶掉，按下去改的常常不是看着的那
// 一层。这一条钉四件：那一排不再有那两颗（菜单没开时屏幕上就该一个也没有）、右键那一行开
// 得出这一层的几条、笔记那一行有它自己的一套而不混着目录的、选了之后真的动的是被点的那一
// 行。最后一件是左键仍要点得着——菜单挂的是内核那个只给右键用的标记，挂错的话整棵就点不
// 动了。
func TestNoteFolderMenuActsOnThatRow(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, f := notes.NewFolder(notes.Library{Version: notes.Version}, "", "现场", now)
	lib, one := notes.NewNote(lib, f.ID, now)
	lib = notes.SetTitle(lib, one.ID, "网关接线", now)
	openNoteStore(t, a, lib)

	// 那一篇得看得见（层是开着的），而顶上那一排没有那两颗：菜单没开时屏幕上就该一个也没有。
	nw := newNoteWindow(a, View{Selected: one.ID, Expanded: []string{notes.RowKey(testAppName, f.ID)}})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()
	for _, name := range []string{"Rename Folder", "Delete Folder"} {
		if n := counted(tt, name); n != 0 {
			t.Errorf("%q is still drawn on the toolbar: %d elements", name, n)
		}
	}

	// 分区与笔记那两种行：分区没有可改的名字，也不该弹出空菜单；笔记有自己的那一套。
	if err := tt.RightClick(testAppName); err != nil {
		t.Fatalf("分区那一行点不着：%v", err)
	}
	tt.Frame()
	if m := tt.Menu(); m != nil {
		t.Errorf("the partition row pops a menu it has nothing to say in: %v", m)
	}
	tt.CloseMenu()
	// 笔记那一行以前不挂菜单，理由是「标题就在正文顶上那一格里改」——可右键点中的常常不是
	// 正在读的那一篇，想改角落里那篇得先点开它（把没存的正文推过闸门）再摸顶上那一排。现在
	// 它有自己的几条，而且不能混进目录的那几条：挪一篇进某层与改某层的名是两件事。
	if err := tt.RightClick("网关接线"); err != nil {
		t.Fatalf("笔记那一行点不着：%v", err)
	}
	tt.Frame()
	noteMenu := tt.Menu()
	for _, want := range []string{"Rename Note", "Pin Note", "Move to Folder", "Copy as Link", "Export This Note", "Delete Note"} {
		if !slices.Contains(noteMenu, want) {
			t.Errorf("the note row's menu has no %q: %v", want, noteMenu)
		}
	}
	for _, not := range []string{"Rename Folder", "Delete Folder", "New Subfolder"} {
		if slices.Contains(noteMenu, not) {
			t.Errorf("the note row offers %q, which is a folder's business: %v", not, noteMenu)
		}
	}
	tt.CloseMenu()

	// 右键目录那一行：这一层的六条都在（新建落在它身上、开合说的是它、改名删层也是它）。
	if err := tt.RightClick("现场"); err != nil {
		t.Fatalf("the folder row cannot be right-clicked: %v", err)
	}
	tt.Frame()
	menu := tt.Menu()
	for _, want := range []string{"New Note Here", "New Subfolder", "Rename Folder", "Collapse This Folder", "Delete Folder"} {
		if !slices.Contains(menu, want) {
			t.Errorf("that row's menu has no %q: %v", want, menu)
		}
	}

	// 先验左键没被夺走：点一篇正文就该换过去。
	tt.CloseMenu()
	if err := tt.Click("网关接线"); err != nil {
		t.Fatalf("挂上菜单后左键点不动那一行了：%v", err)
	}
	tt.Frame()
	if nw.view.Selected != one.ID {
		t.Errorf("点笔记那一行之后选中的是 %q，要的是 %q", nw.view.Selected, one.ID)
	}

	// 改名：菜单那一条把弹窗叫出来，名字在弹窗那一格里改。
	if err := tt.RightClick("现场"); err != nil {
		t.Fatalf("right-click the folder row again: %v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Rename Folder"); err != nil {
		t.Fatalf("the folder menu has no way to rename it: %v", err)
	}
	tt.Frame()
	if nw.edit != f.ID || nw.name != "现场" {
		t.Fatalf("the menu left edit=%q name=%q, want that folder with its own name", nw.edit, nw.name)
	}
	// 弹窗得真在屏幕上：以前答句画在侧栏顶上那条窄排，列一折起来（NoTree）整块就不画，
	// 名字改到一半就丢了。
	if !tt.HasText("Folder Name") {
		t.Errorf("the rename dialog did not come up; screen text: %q", tt.Texts())
	}
	// 草稿归弹窗自己那份（改名要「真改了」才允许按下提交），所以这里像在框里敲字：打开时
	// 名字整段选中，Type 直接把它换掉。
	tt.Type("接线")
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatalf("the rename dialog offers no way to save: %v", err)
	}
	tt.Frame()
	if got, ok := a.noteLib.FolderByID(f.ID); !ok || got.Name != "接线" {
		t.Errorf("the folder reads %+v (found %v), want 接线", got, ok)
	}
	if nw.edit != "" || nw.editOpen {
		t.Errorf("the dialog stayed up with edit=%q open=%v after the name landed", nw.edit, nw.editOpen)
	}

	// 取消那一条要把目标一起收干净：留着 edit 就是一次没人应答的改名，下一帧又会把弹窗
	// 顶回来。
	if err := tt.RightClick("接线"); err != nil {
		t.Fatalf("right-click the renamed folder: %v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Rename Folder"); err != nil {
		t.Fatalf("the folder menu has no way to rename it: %v", err)
	}
	tt.Frame()
	tt.Type("改了一半")
	tt.Frame()
	if err := tt.Click("Cancel"); err != nil {
		t.Fatalf("the rename dialog offers no way to back out: %v", err)
	}
	tt.Frame()
	if nw.edit != "" || nw.editOpen {
		t.Errorf("backing out left edit=%q open=%v, want both cleared", nw.edit, nw.editOpen)
	}
	if got, _ := a.noteLib.FolderByID(f.ID); got.Name != "接线" {
		t.Errorf("backing out still wrote the name: %q", got.Name)
	}

	// 键盘那一路：Enter 提交时库的弹窗不会让那棵按钮亮（它把两路合成一次提交，只告诉宿主
	// 窗口关了），所以认「关上时名字变了」才落得了盘。
	if err := tt.RightClick("接线"); err != nil {
		t.Fatalf("right-click the folder to rename it by key: %v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Rename Folder"); err != nil {
		t.Fatalf("the folder menu has no way to rename it: %v", err)
	}
	tt.Frame()
	tt.Type("用回车改")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got, ok := a.noteLib.FolderByID(f.ID); !ok || got.Name != "用回车改" {
		t.Errorf("Enter 提交之后目录读作 %+v（found %v），要的是「用回车改」", got, ok)
	}
	if nw.edit != "" || nw.editOpen {
		t.Errorf("Enter 提交之后弹窗状态留着 edit=%q open=%v", nw.edit, nw.editOpen)
	}

	// 删除：弹窗里三挡都在，答的是「删到哪一档」。
	if err := tt.RightClick("用回车改"); err != nil {
		t.Fatalf("right-click the renamed folder: %v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Delete Folder"); err != nil {
		t.Fatalf("the folder menu has no way to delete it: %v", err)
	}
	tt.Frame()
	// 居中的弹窗得自己说是哪一层，否则还得回头去对右键点的是哪一行。
	if !tt.HasText("Only This Layer") {
		t.Errorf("the delete dialog did not come up; screen text: %q", tt.Texts())
	}
	if err := tt.Click("Everything Inside"); err != nil {
		t.Fatalf("the delete dialog offers no way to take the folder with what is inside: %v", err)
	}
	tt.Frame()
	if _, ok := a.noteLib.FolderByID(f.ID); ok {
		t.Error("the folder survived the cascade delete")
	}
	if _, ok := a.noteLib.NoteByID(one.ID); ok {
		t.Error("the note inside it survived the cascade delete")
	}
	if nw.askFolder != "" || nw.askOpen {
		t.Errorf("the dialog stayed up with askFolder=%q open=%v", nw.askFolder, nw.askOpen)
	}
}

// 树上右键一篇，动的是「那一篇」而不是「正在读的那一篇」：正文只有一份，改一篇角落里
// 的旧笔记不该把人正写着的那一屏顶掉。这一条钉五件——改标题走的是带全库双链改写的那一路
// （只改索引等于把 [[旧标题]] 全变成断链）、钉住与挪层认的是被点的那行、复制为双链写出去
// 的是 [[标题]] 而不是 ID、顶上那颗删除先问一句而不是一按就删、删完留着没被点的那一篇。
func TestNoteRowMenuEditsThatNote(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, f := notes.NewFolder(notes.Library{Version: notes.Version}, "", "现场", now)
	lib, far := notes.NewNote(lib, "", now)
	lib = notes.SetTitle(lib, far.ID, "角落里的一篇", now)
	lib, reading := notes.NewNote(lib, f.ID, now)
	lib = notes.SetTitle(lib, reading.ID, "正在读的一篇", now)
	// 正文里那一句双链是「改标题要连着改写全库引用」这条承诺的证人。
	lib = noteTestBody(lib, reading.ID, "参见 [[角落里的一篇]] 的接线。\n")
	openNoteStore(t, a, lib)

	// 剪贴板是整台机器共享的，跑一趟测试不该把人刚拷的东西顶掉：换掉那一步，事后还原。
	var copied string
	older := noteCopyText
	noteCopyText = func(s string) { copied = s }
	defer func() { noteCopyText = older }()

	nw := newNoteWindow(a, View{Selected: reading.ID, Expanded: []string{notes.RowKey(testAppName, f.ID)}})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	// 改名：弹窗叫出来的是那一篇，view.Selected 一动不动。
	if err := tt.RightClick("角落里的一篇"); err != nil {
		t.Fatalf("笔记那一行点不着：%v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Rename Note"); err != nil {
		t.Fatalf("笔记那一行没有改名：%v", err)
	}
	tt.Frame()
	if nw.noteEdit != far.ID || nw.noteName != "角落里的一篇" {
		t.Fatalf("改名格里的目标是 noteEdit=%q noteName=%q，要的是那一篇与它的标题", nw.noteEdit, nw.noteName)
	}
	if !tt.HasText("Note Title") {
		t.Errorf("改标题的弹窗没出来；屏幕上的文字：%q", tt.Texts())
	}
	tt.Type("改了名的篇")
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatalf("弹窗里没有提交那一颗：%v", err)
	}
	tt.Frame()
	if n, ok := a.noteLib.NoteByID(far.ID); !ok || n.Title != "改了名的篇" {
		t.Errorf("那一篇读作 %+v（found %v），要「改了名的篇」", n, ok)
	}
	// 全库那句 [[旧标题]] 必须跟着换——这是从菜单里改名与在正文里改名的同一条路。
	if n, _ := a.noteLib.NoteByID(reading.ID); !strings.Contains(n.Body, "[[改了名的篇]]") {
		t.Errorf("引用没跟着改写，正文是 %q", n.Body)
	}
	if nw.view.Selected != reading.ID {
		t.Errorf("给另一篇改了名之后选中的是 %q，要留着正在读的 %q", nw.view.Selected, reading.ID)
	}
	if nw.noteEdit != "" || nw.noteEditOpen {
		t.Errorf("提交之后弹窗状态留着 noteEdit=%q open=%v", nw.noteEdit, nw.noteEditOpen)
	}

	// 取消那一路不能写：库里留着旧名，目标一起收干净。
	if err := tt.RightClick("改了名的篇"); err != nil {
		t.Fatalf("改完名之后那一行找不着：%v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Rename Note"); err != nil {
		t.Fatalf("笔记那一行没有改名：%v", err)
	}
	tt.Frame()
	tt.Type("改了一半")
	tt.Frame()
	if err := tt.Click("Cancel"); err != nil {
		t.Fatalf("弹窗里没有退出那一颗：%v", err)
	}
	tt.Frame()
	if n, _ := a.noteLib.NoteByID(far.ID); n.Title != "改了名的篇" {
		t.Errorf("退出去还是把标题写了：%q", n.Title)
	}
	if nw.noteEdit != "" || nw.noteEditOpen {
		t.Errorf("退出之后留着 noteEdit=%q open=%v", nw.noteEdit, nw.noteEditOpen)
	}

	// 钉住与挪层：认的都是右键点中的那一行，不是正在读的那一篇。
	if err := tt.RightClick("改了名的篇"); err != nil {
		t.Fatalf("那一行找不着：%v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Pin Note"); err != nil {
		t.Fatalf("笔记那一行没有钉住：%v", err)
	}
	tt.Frame()
	if n, _ := a.noteLib.NoteByID(far.ID); !n.Pinned {
		t.Error("钉住那一条钉的是别的篇")
	}
	if n, _ := a.noteLib.NoteByID(reading.ID); n.Pinned {
		t.Error("钉住落到正在读的那一篇上了")
	}
	if err := tt.RightClick("改了名的篇"); err != nil {
		t.Fatalf("那一行找不着：%v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Move to Folder", "现场"); err != nil {
		t.Fatalf("「移动到目录」里没有那一层：%v", err)
	}
	tt.Frame()
	if n, _ := a.noteLib.NoteByID(far.ID); n.Folder != f.ID {
		t.Errorf("那一篇还在目录 %q 里，要挪进 %q", n.Folder, f.ID)
	}

	// 复制为双链：拷出去的是 [[标题]]，贴到另一篇里就把两篇链上。
	if err := tt.RightClick("改了名的篇"); err != nil {
		t.Fatalf("那一行找不着：%v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Copy as Link"); err != nil {
		t.Fatalf("笔记那一行没有复制为双链：%v", err)
	}
	tt.Frame()
	if copied != "[[改了名的篇]]" {
		t.Errorf("剪贴板里是 %q，要 [[改了名的篇]]", copied)
	}
	if nw.copyLink != "" {
		t.Errorf("复制的意图没被收掉：copyLink=%q", nw.copyLink)
	}

	// 顶上那颗删除现在是问一句：以前「第一下摆一行危言、第二下才真删」，可那一行说的是
	// 正在读的那一篇，换篇之后第二下就会删错对象。
	if err := tt.Click("Delete Note"); err != nil {
		t.Fatalf("顶上那颗删除摸不着：%v", err)
	}
	tt.Frame()
	if nw.askNote != reading.ID || !nw.askNoteOpen {
		t.Errorf("按第一下之后 askNote=%q open=%v，要问的是正在读的这篇", nw.askNote, nw.askNoteOpen)
	}
	if _, ok := a.noteLib.NoteByID(reading.ID); !ok {
		t.Fatal("一次点击就把正文删了")
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatalf("危险弹窗里没有退出那一颗：%v", err)
	}
	tt.Frame()
	if nw.askNote != "" || nw.askNoteOpen {
		t.Errorf("退出之后留着 askNote=%q open=%v", nw.askNote, nw.askNoteOpen)
	}

	// 从菜单里删另一篇：答句里带着是哪一篇，删完正在读的那一篇还在原位。
	if err := tt.RightClick("改了名的篇"); err != nil {
		t.Fatalf("那一行找不着：%v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Delete Note"); err != nil {
		t.Fatalf("笔记那一行没有删除：%v", err)
	}
	tt.Frame()
	if !tt.HasText(fmt.Sprintf("Delete %s", "改了名的篇")) {
		t.Errorf("删除弹窗没说自己问的是哪一篇；屏幕上的文字：%q", tt.Texts())
	}
	if err := tt.Click("Delete"); err != nil {
		t.Fatalf("危险弹窗里没有删除那一颗：%v", err)
	}
	tt.Frame()
	if _, ok := a.noteLib.NoteByID(far.ID); ok {
		t.Error("那一篇活过了删除")
	}
	if _, ok := a.noteLib.NoteByID(reading.ID); !ok {
		t.Error("删另一篇把正在读的那一篇带走了")
	}
	if nw.view.Selected != reading.ID {
		t.Errorf("删完选中的是 %q，要留着正在读的 %q", nw.view.Selected, reading.ID)
	}
}

// view.Folder 是从 settings 读回来的，而那一层可能被另一扇窗口（或另一个 app）删了：
// ID 发虚时新建的一篇要落在根上，而不是丢进一个不存在的位置——树里翻不到它，人只当
// 加号坏了。
func TestNoteNewLandsOnTheRootWhenItsFolderIsGone(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "先写着的一篇", now)
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID, Folder: "gone"})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()
	if err := tt.Click("New Note"); err != nil {
		t.Fatalf("the plus is not reachable: %v", err)
	}
	tt.Frame()

	if len(a.noteLib.Notes) != 2 {
		t.Fatalf("the library holds %d notes after the plus, want the old one and a new one", len(a.noteLib.Notes))
	}
	for _, n := range a.noteLib.Notes {
		if n.ID != one.ID && n.Folder != "" {
			t.Errorf("the new note landed in folder %q, which the library does not have", n.Folder)
		}
	}
	if nw.view.Folder != "" {
		t.Errorf("the stale folder id survived the click: %q", nw.view.Folder)
	}
	// 树里要看得见它：行上的名字是翻译过的那一句（notes.UntitledLabel 只是库里的占位串）。
	if !tt.HasText("Untitled") {
		t.Errorf("the new note is not in the tree; screen text: %q", tt.Texts())
	}
}

// 改「选中了哪一篇」就发生在画这一帧的闭包里：左列那一排排在正文之前，而正文要画的
// 正是它们刚定下来的那一篇。notesView 开头取的那一份草稿因此可能慢一拍——一篇都没
// 选中时那是 nil（标题那一行直接踩空），从一篇切到另一篇时画的是上一篇的正文与块。
// 正文那一格得自己按「此刻选中的那一篇」重取一次。
func TestTheBodyFollowsTheNotePickedInTheSameFrame(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "带标题的一篇", now)
	lib = noteTestBody(lib, one.ID, "# 第一段\n")
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	// 先按加号：按下去之前一篇都没选中，旧写法拿的就是那份 nil 草稿。
	if err := tt.Click("New Note"); err != nil {
		t.Fatalf("the plus is not reachable: %v", err)
	}
	tt.Frame()
	if nw.view.Selected == "" {
		t.Fatal("the plus did not move the selection to the note it made")
	}
	if tt.HasText("No Note Selected") {
		t.Error("the body is still the empty state after the note was made")
	}

	// 再从树上点回原有那一篇：同一帧里换了一篇，正文与那一列块都得跟着换过去。
	if err := tt.Click("带标题的一篇"); err != nil {
		t.Fatalf("that note is not in the tree: %v", err)
	}
	tt.Frame()
	if nw.view.Selected != one.ID {
		t.Fatalf("after clicking the row the selection is %q, want %q", nw.view.Selected, one.ID)
	}
	d := a.noteDraftOf(one.ID)
	if d == nil || d.state == nil || d.state.Buffer == nil {
		t.Fatal("that note has no draft to draw")
	}
	want := notes.Blocks(d.state.Buffer.String())
	if len(want) == 0 {
		t.Fatal("the fixture body has no block to point at")
	}
	if len(nw.blocks) != len(want) {
		t.Errorf("the block list has %d blocks, want the %d of the note being drawn", len(nw.blocks), len(want))
	}
}

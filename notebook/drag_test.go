package notebook

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
)

// 拖一篇到另一档分区那一行上：一次拖放要同时改两处。只改来源标签，下一次读盘按盘上那一段
// 派生又把它拉回原来那一档（拖了个寂寞）；只改路径，行尾那一枚还说着老 app。落点那一档还要
// 自己展开，否则刚拖过去的篇藏在一档塌着的分区里，与「拖丢了」看不出区别。
func TestNoteTreeDragOntoAnotherPartition(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "网关接线", now)
	lib = notes.SetAppSource(lib, one.ID, testAppName, now)
	openNoteStore(t, a, lib)
	before, _ := a.noteLib.NoteByID(one.ID)
	root := a.noteStoreRoot()
	if err := os.MkdirAll(filepath.Join(root, "notes", "iotgo-xt"), 0o700); err != nil {
		t.Fatal(err)
	}
	a.noteScanParts()

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()
	from, ok := tt.Find("网关接线")
	if !ok {
		t.Fatal("那一篇在屏幕上没有一行可拖：分区那一档本默认开着")
	}
	to, ok := tt.Find("iotgo-xt")
	if !ok {
		t.Fatal("盘上那层空目录没在树上露面，拖过去没有落点")
	}
	noteDragTo(tt, from, to)
	tt.Frame()

	n, ok := a.noteLib.NoteByID(one.ID)
	if !ok {
		t.Fatal("拖完那一篇不在了")
	}
	if got := notes.AppTagOf(n.Tags); got != "iotgo-xt" {
		t.Errorf("拖完来源标签还是 %q，没跟着换档", got)
	}
	if rel := filepath.ToSlash(n.External); !strings.HasPrefix(rel, "notes/iotgo-xt/") {
		t.Errorf("索引里的路径是 %q，没挪进 notes/iotgo-xt/", rel)
	}
	// 老位置不该剩一支：剩了就是孤儿，下一次读盘会被当「用户新丢进来的」再收一篇。
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(before.External))); err == nil {
		t.Errorf("老位置 %q 还留着那支正文", before.External)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(n.External))); err != nil {
		t.Errorf("新位置读不到正文文件 %q: %v", n.External, err)
	}
	if !slices.Contains(nw.view.Expanded, notes.PartitionKey("iotgo-xt")) {
		t.Errorf("落点那一档没展开（%v），那一篇上不了屏", nw.view.Expanded)
	}
	if counted(tt, "网关接线") == 0 {
		t.Error("搬家以后那一行从树上消失了")
	}
}

// 拖到自己已经站着的那一档上什么也不该发生：Takes 先说不收（不给那一行描边），落盘那一头
// 也拒（不白改一次 Updated，也不惊动另一个窗口）。少这一条，一次失手的拖放就叫整本库抖一下。
func TestNoteTreeDragOntoItsOwnPartition(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "本家的一篇", now)
	lib = notes.SetAppSource(lib, one.ID, testAppName, now)
	openNoteStore(t, a, lib)
	before, _ := a.noteLib.NoteByID(one.ID)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()
	from, ok := tt.Find("本家的一篇")
	if !ok {
		t.Fatal("那一篇在屏幕上没有一行可拖")
	}
	// 分区那一行的名字与行尾那枚来源同名，Find 取第一个：摊树时分区在上，拿到的就是那一行。
	to, ok := tt.Find(testAppName)
	if !ok {
		t.Fatal("本家那一档没在树上露面")
	}
	noteDragTo(tt, from, to)
	tt.Frame()

	n, _ := a.noteLib.NoteByID(one.ID)
	if n.External != before.External || n.Updated != before.Updated || notes.AppTagOf(n.Tags) != testAppName {
		t.Errorf("拖回自己那一档却改了库：%q %q %v", n.External, n.Updated, n.Tags)
	}
	if a.noteWarn != "" {
		t.Errorf("一次没收的拖放报了警告：%q", a.noteWarn)
	}
}

// 拖到目录那一行上也要能落：以前只有分区那一行接得住，一篇想换个层就得走「先拖到正文里
// 再改归属」那条根本不存在的路。一次拖放要改两处——层是索引里的 Folder，档是盘上那一段路径
// 加来源标签（见 noteMoveNote：先换层再改档，SetPartition 判的是它当时看到的父链）。落点那一
// 行还要自己摊开，否则刚拖进去的篇藏在一层塌着的目录里，与「拖丢了」看不出区别。
//
// 末了再拖一次同样的：原地一拖不该写盘（白改一次 Updated，还会惊动另一个窗口）。
func TestNoteTreeDragNoteOntoFolderRow(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, f := notes.NewFolder(notes.Library{Version: notes.Version}, "", "现场", now)
	lib, one := notes.NewNote(lib, "", now)
	lib = notes.SetTitle(lib, one.ID, "网关接线", now)
	lib = notes.SetAppSource(lib, one.ID, testAppName, now)
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()
	from, ok := tt.Find("网关接线")
	if !ok {
		t.Fatal("那一篇在屏幕上没有一行可拖：分区那一档本默认开着")
	}
	to, ok := tt.Find("现场")
	if !ok {
		t.Fatal("空着的那层目录没在树上露面，拖过去没有落点")
	}
	noteDragTo(tt, from, to)
	tt.Frame()

	n, ok := a.noteLib.NoteByID(one.ID)
	if !ok {
		t.Fatal("拖完那一篇不在了")
	}
	if n.Folder != f.ID {
		t.Errorf("那一篇还在 %q 那一层，没进现场", n.Folder)
	}
	// 树里的行要跟着换到那一层下面（键是「分区/ID」，层变了键不变；这里看的是它挂在哪一
	// 层里——反查得到才算摊树承认它进了那一层）。
	if nw.treeKeys[one.ID] != notes.RowKey(testAppName, one.ID) {
		t.Errorf("反查到的行键是 %q，不是本家分区里那一行", nw.treeKeys[one.ID])
	}
	if !slices.Contains(nw.view.Expanded, notes.RowKey(testAppName, f.ID)) {
		t.Errorf("落点那一层没展开（%v），那一篇上不了屏", nw.view.Expanded)
	}
	if counted(tt, "网关接线") == 0 {
		t.Error("挪层以后那一行从树上消失了")
	}
	// 原地再拖一次：同一个落点、同一篇，什么都不该动。
	moved := n
	from, ok = tt.Find("网关接线")
	if !ok {
		t.Fatalf("挪完那一层里看不见那一篇：%q", tt.Texts())
	}
	to, ok = tt.Find("现场")
	if !ok {
		t.Fatal("那一层的那一行不在了，没法再拖一次")
	}
	noteDragTo(tt, from, to)
	tt.Frame()
	if n, _ = a.noteLib.NoteByID(one.ID); n.Updated != moved.Updated || n.Folder != moved.Folder {
		t.Errorf("原地一拖还是写了盘：folder %q→%q updated %q→%q", moved.Folder, n.Folder, moved.Updated, n.Updated)
	}
}

// 目录那一行也能拖：拖到别的目录行上是换父层，而换父层有两刀致命——把自己塞进自己身上、
// 塞进自己的子孙里，一下去整棵树就没有根，后果不是报错而是每个列目录的地方都转不完。所以
// 这两刀都要当场挡下来。另一件是目录拖到分区那一行上：一层目录不属于任何一档（档是它里面那
// 些篇在盘上那一段路径算出来的），收下只会得到一次「看着能落、落下去没反应」。
func TestNoteTreeDragFolderOntoFolderRow(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, outer := notes.NewFolder(notes.Library{Version: notes.Version}, "", "现场", now)
	lib, inner := notes.NewFolder(lib, "", "车间", now)
	lib, one := notes.NewNote(lib, inner.ID, now)
	lib = notes.SetTitle(lib, one.ID, "网关接线", now)
	lib = notes.SetAppSource(lib, one.ID, testAppName, now)
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID, Expanded: []string{notes.RowKey(testAppName, inner.ID)}})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()
	from, ok := tt.Find("车间")
	if !ok {
		t.Fatalf("那一层目录没有一行可拖：%q", tt.Texts())
	}
	to, ok := tt.Find("现场")
	if !ok {
		t.Fatal("另一层目录没在树上露面，拖过去没有落点")
	}
	noteDragTo(tt, from, to)
	tt.Frame()

	if f, ok := a.noteLib.FolderByID(inner.ID); !ok || f.Parent != outer.ID {
		t.Errorf("车间的父层是 %+v（找到 %v），要的是现场", f, ok)
	}
	// 落点摊开了，所以「把现场塞进它的子孙车间里」这一拖在屏幕上是摆得出的——正是它必须
	// 被挡下来的那一次。
	if !slices.Contains(nw.view.Expanded, notes.RowKey(testAppName, outer.ID)) {
		t.Fatalf("落点现场那一层没展开（%v），下一步的成环一拖摆不出来", nw.view.Expanded)
	}
	before, _ := a.noteLib.FolderByID(outer.ID)
	from, ok = tt.Find("现场")
	if !ok {
		t.Fatalf("现场那一层没有一行可拖：%q", tt.Texts())
	}
	to, ok = tt.Find("车间")
	if !ok {
		t.Fatal("车间那一层不在了，没法拖出成环的一拖")
	}
	noteDragTo(tt, from, to)
	tt.Frame()
	if after, _ := a.noteLib.FolderByID(outer.ID); after.Parent != before.Parent || after.Order != before.Order {
		t.Errorf("把一层塞进了它自己的子孙：%+v，原本是 %+v", after, before)
	}

	// 目录拖到分区那一行：没有这回事，一行也不该动。
	if err := tt.Click("网关接线"); err != nil {
		t.Fatalf("正文那一行点不着：%v", err)
	}
	tt.Frame()
	beforeInner, _ := a.noteLib.FolderByID(inner.ID)
	partRow, ok := tt.Find(testAppName)
	if !ok {
		t.Fatal("本家那一档没在树上露面")
	}
	from, ok = tt.Find("车间")
	if !ok {
		t.Fatalf("车间那一层没了，拖不出这一笔：%q", tt.Texts())
	}
	noteDragTo(tt, from, partRow)
	tt.Frame()
	if after, _ := a.noteLib.FolderByID(inner.ID); after.Parent != beforeInner.Parent {
		t.Errorf("把一层目录拖到了分区那一行上，父层就成了 %q", after.Parent)
	}
}

// 搜索态整棵都不收这一拖：那时 Flatten 把每一层都摊开、把命中的父链补齐，屏幕上挨着的两行
// 在树里未必真相邻，而库那两式一律拒带筛选的一拖（按筛出来的相邻关系重排，会把没显示的那几
// 篇排到不知道哪儿去）。这里钉的是界面上那一头也不给描边、不写库——亮了又落不下去最伤。
func TestNoteTreeDragDoesNothingWhileSearching(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, outer := notes.NewFolder(notes.Library{Version: notes.Version}, "", "现场", now)
	lib, inner := notes.NewFolder(lib, outer.ID, "车间", now)
	lib, one := notes.NewNote(lib, inner.ID, now)
	lib = notes.SetTitle(lib, one.ID, "网关接线", now)
	lib = notes.SetAppSource(lib, one.ID, testAppName, now)
	openNoteStore(t, a, lib)

	// 两层都先开着：清掉搜索词以后那一篇还得看得见，才拖得出「同一个落点第二次」那一笔。
	nw := newNoteWindow(a, View{
		Selected: one.ID,
		Query:    "网关",
		Expanded: []string{notes.PartitionKey(testAppName), notes.RowKey(testAppName, outer.ID), notes.RowKey(testAppName, inner.ID)},
	})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()
	from, ok := tt.Find("网关接线")
	if !ok {
		t.Fatalf("命中那一篇没上屏：%q", tt.Texts())
	}
	to, ok := tt.Find("现场")
	if !ok {
		t.Fatalf("命中的父链没把现场那一层带上屏：%q", tt.Texts())
	}
	noteDragTo(tt, from, to)
	tt.Frame()

	n, _ := a.noteLib.NoteByID(one.ID)
	if n.Folder != inner.ID {
		t.Errorf("搜索态里一次拖放改了层：%q，要它什么都不动", n.Folder)
	}
	if nw.view.Query != "网关" {
		t.Errorf("一次没收的拖放把搜索词都顶掉了：%q", nw.view.Query)
	}
	if a.noteWarn != "" {
		t.Errorf("一次没收的拖放报了警告：%q", a.noteWarn)
	}
	// 同一个落点，把搜索词清掉就该收：不钉这一句，上面那三条断言分不清是「搜索态不收」还
	// 是「这一拖本来就永远落不下去」。
	nw.view.Query = ""
	tt.Frame()
	from, ok = tt.Find("网关接线")
	if !ok {
		t.Fatalf("清掉搜索词后那一篇没上屏：%q", tt.Texts())
	}
	to, ok = tt.Find("现场")
	if !ok {
		t.Fatalf("清掉搜索词后现场那一层没上屏：%q", tt.Texts())
	}
	noteDragTo(tt, from, to)
	tt.Frame()
	if n, _ = a.noteLib.NoteByID(one.ID); n.Folder != outer.ID {
		t.Errorf("不搜索时同一个落点没收这一拖，篇还在 %q", n.Folder)
	}
}

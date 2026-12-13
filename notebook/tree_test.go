package notebook

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
)

// 滑到下面再点一篇，树不得弹回顶上。换篇若连左边一起 DynamicOn 重装，List 会丢滚动。
func TestNoteTreeKeepsScrollWhenSelecting(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib := notes.Library{Version: notes.Version}
	ids := make([]string, 0, 40)
	for i := 0; i < 40; i++ {
		var n notes.Note
		lib, n = notes.NewNote(lib, "", now)
		lib = notes.SetTitle(lib, n.ID, fmt.Sprintf("笔记 %02d", i), now)
		ids = append(ids, n.ID)
	}
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: ids[0]})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	first, ok := tt.AccessNamed("笔记 00")
	if !ok {
		t.Fatal("first note missing")
	}
	for range 25 {
		tt.Scroll(ui.Point{X: first.Bounds.X + 40, Y: 320}, 0, 60)
	}
	tt.Frame()

	const target = "笔记 35"
	before, ok := tt.AccessNamed(target)
	if !ok || before.Offscreen {
		t.Fatalf("after scrolling, %q should show: ok=%v offscreen=%v", target, ok, before.Offscreen)
	}
	yBefore := before.Bounds.Y

	if err := tt.Click(target); err != nil {
		t.Fatalf("click %q: %v", target, err)
	}
	tt.Frame()

	if nw.view.Selected != ids[35] {
		t.Fatalf("selected %q, want %q", nw.view.Selected, ids[35])
	}
	after, ok := tt.AccessNamed(target)
	if !ok {
		t.Fatal("target vanished after click")
	}
	if after.Offscreen {
		t.Fatal("target went offscreen after click — list jumped")
	}
	// 若整列重装回到顶，这一行会跑到 aside 顶附近（通常 < 150）。
	if yBefore > 220 && after.Bounds.Y < 150 {
		t.Errorf("tree jumped to top after select: Y was %.0f, now %.0f", yBefore, after.Bounds.Y)
	}
}

// 库中只有一篇笔记、view.Selected 为空时，树上的光标必须落在「无」那一格。若它落在
// 第一行（ chosen 为空串时按零值算下标就是这个下场），列表认为索引没变、不报变更，
// 用户第一次点击就打不开。这一条在换用 data.Tree 之后仍然成立：库按 key 找那一行，
// 找不到就把光标归 -1，而不是压在首行上。
func TestNoteTreeOpensItsOnlyNote(t *testing.T) {
	a := newTestApp(t)
	a.noteStore = notes.NewStore("", "")
	a.noteReady = true
	a.noteDrafts = map[string]*noteDraft{}
	a.noteLib = notes.Library{Notes: []notes.Note{{ID: "n1", Title: "单击可开"}}}

	nw := newNoteWindow(a, View{})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	// 点击唯一那篇：应该打开它，把 view.Selected 写成它的 ID。
	if err := tt.Click("单击可开"); err != nil {
		t.Fatalf("click the only note row: %v", err)
	}
	tt.Frame()

	if nw.view.Selected != "n1" {
		t.Errorf("after clicking the only note, view.Selected = %q, want %q", nw.view.Selected, "n1")
	}
}

// view.Selected 里存的是上一次会话的笔记 ID，但库里已经没这篇了（被另一窗口删了）。
// 那一个 key 不在屏幕上，光标同样得落在「无」：压在首行的话，点替代那一篇就不算变更，
// 那篇永远打不开。
func TestNoteTreeOpensWhenSelectedIDIsStale(t *testing.T) {
	a := newTestApp(t)
	a.noteStore = notes.NewStore("", "")
	a.noteReady = true
	a.noteDrafts = map[string]*noteDraft{}
	a.noteLib = notes.Library{Notes: []notes.Note{{ID: "n2", Title: "替代篇"}}}

	// 模拟从 settings 读了一个已经不存在的选中 ID
	nw := newNoteWindow(a, View{Selected: "gone"})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	if err := tt.Click("替代篇"); err != nil {
		t.Fatalf("click the replacement note: %v", err)
	}
	tt.Frame()

	if nw.view.Selected != "n2" {
		t.Errorf("after clicking the replacement, view.Selected = %q, want %q", nw.view.Selected, "n2")
	}
}

// 树那一列目录上的箭头。展开态有两个形状（库要的 ui.Selection 与 settings 里那份
// []string），每帧来回搬一次：漏了画前那一步，箭头按下去这一帧就看不见里面的行；漏了
// 画后那一步，看得见但下次开窗口又缩回去。两头的毛病都表现为「按了没反应」，所以一次
// 按到底、再按回来，两头一起验。
func TestNoteTreeArrowFoldsItsFolder(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, f := notes.NewFolder(notes.Library{Version: notes.Version}, "", "现场", now)
	lib, one := notes.NewNote(lib, f.ID, now)
	lib = notes.SetTitle(lib, one.ID, "网关接线", now)
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	// 收着的那一层也得有箭头：Flatten 不替没展开的层带下子行，库在这一帧里看不见任何
	// 孩子，全靠 Item.Kids 那一句「里面还有」。缺了它，箭头不画，这一层从此开不了。
	if err := tt.Click(fmt.Sprintf("Expand %s", "现场")); err != nil {
		t.Fatalf("the shut folder has no arrow to open it: %v", err)
	}
	tt.Frame()
	if counted(tt, "网关接线") == 0 {
		t.Fatal("the arrow did not show what is inside that folder")
	}
	if !nw.view.expanded(notes.RowKey(testAppName, f.ID)) {
		// 名单里存的是行身份而不是库 ID：分区那一档开着时同一层目录在几个分区下各有一行，
		// 只有键说得清点开的到底是哪一行。
		t.Errorf("opening that fold left the saved list untouched: %v", nw.view.Expanded)
	}
	// 箭头只管开合，不回答「在读哪一篇」：那一下点的是「想看看里面」。
	if nw.view.Selected != "" {
		t.Errorf("the arrow also selected %q", nw.view.Selected)
	}

	if err := tt.Click(fmt.Sprintf("Expand %s", "现场")); err != nil {
		t.Fatalf("the open folder lost its arrow: %v", err)
	}
	tt.Frame()
	if counted(tt, "网关接线") != 0 {
		t.Error("the second click did not fold it back up")
	}
	if nw.view.expanded(f.ID) || nw.view.expanded(notes.RowKey(testAppName, f.ID)) {
		// 两种写法都不许留着：裸 ID 那条是升级前存下的，Flatten 认它，留着就等于这一层
		// 永远折不上——箭头按下去只改了键那一条，旧条目还把它顶着展开。
		t.Errorf("folding it back left it in the saved list: %v", nw.view.Expanded)
	}
}

// 点目录那一行（不是箭头）也要折得上。这一条以前是坏的：enterFolder 写的确实是
// view.Expanded，可同一帧画完树以后 keepOpen 又按着 treeOpen 把名单整个覆回去——两处各
// 写一个真相，谁后写谁赢，于是那一下只把选中挪了挪，看上去就是「目录折不上」。现在名单
// 只有一个写入者，行那一下翻的是这一帧那份 ui.Selection。
func TestNoteTreeFolderRowClickFolds(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, f := notes.NewFolder(notes.Library{Version: notes.Version}, "", "现场", now)
	lib, one := notes.NewNote(lib, f.ID, now)
	lib = notes.SetTitle(lib, one.ID, "网关接线", now)
	openNoteStore(t, a, lib)

	key := notes.RowKey(testAppName, f.ID)
	nw := newNoteWindow(a, View{Expanded: []string{key}})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()
	if counted(tt, "网关接线") == 0 {
		t.Fatal("前提不成立：那一层本来就该开着")
	}

	if err := tt.Click("现场"); err != nil {
		t.Fatalf("没有「现场」这一行可点：%v", err)
	}
	tt.Frame()
	if counted(tt, "网关接线") != 0 {
		t.Error("点了目录行没能折上（子行还在屏幕上）")
	}
	// 点一层同时是把新建的落点挪过去：那一句「在这层里新建」靠的就是这一笔。
	if nw.view.Folder != f.ID {
		t.Errorf("点目录行之后落点是 %q，要的是那一层 %q", nw.view.Folder, f.ID)
	}

	// 再点一次开得回来，而且折掉的那一次没在名单里留下第二个真相。
	if err := tt.Click("现场"); err != nil {
		t.Fatalf("折上以后点不回那一行：%v", err)
	}
	tt.Frame()
	if counted(tt, "网关接线") == 0 {
		t.Fatalf("折上以后点不开了：Expanded=%v", nw.view.Expanded)
	}
	if !nw.view.expanded(key) || nw.view.expanded(f.ID) {
		t.Errorf("名单里的形状不对： Expanded=%v", nw.view.Expanded)
	}
}

// 分区那一档也折得上，而且折上以后不会自己弹回来。以前它压根不看展开名单（Flatten 把每
// 一档都摊开），而 syncOpen 又按「本帧带不带子行」强开——那个箭头按下去只是白按。这一条
// 同时钉住播种那一笔：老名单里从没写过 @名，第一次打开得是摊着的（否则升级后一眼就是「笔记
// 没了」），而人自己折掉的那一档第二帧不该又被顶开。
func TestNoteTreePartitionRowFolds(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "网关接线", now)
	lib = notes.SetAppSource(lib, one.ID, testAppName, now)
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()
	pk := notes.PartitionKey(testAppName)
	if counted(tt, "网关接线") == 0 {
		t.Fatalf("没见过的那一档第一次打开就该摊着：Expanded=%v", nw.view.Expanded)
	}
	if !slices.Contains(nw.view.Parts, testAppName) {
		t.Errorf("补过的那一档没进看过的名单：%v", nw.view.Parts)
	}

	if err := tt.Click(fmt.Sprintf("Expand %s", testAppName)); err != nil {
		t.Fatalf("分区那一行没有箭头可点：%v", err)
	}
	tt.Frame()
	if counted(tt, "网关接线") != 0 {
		t.Fatal("分区折不上：箭头点完那一篇还在屏幕上")
	}
	if nw.view.expanded(pk) {
		t.Errorf("折上了名单里却还记着它：%v", nw.view.Expanded)
	}
	// 那一行本身还得在、还得带着箭头：塌着的一档看不见孩子，全凭那一句「里面还有」。
	// 开回来再折一次：折掉的那一档下一帧还塌着，才算记住了人做的那件事。
	if err := tt.Click(fmt.Sprintf("Expand %s", testAppName)); err != nil {
		t.Fatalf("折掉以后开不回来了：%v", err)
	}
	tt.Frame()
	if counted(tt, "网关接线") == 0 {
		t.Fatalf("箭头开不回来：Expanded=%v", nw.view.Expanded)
	}
	if err := tt.Click(fmt.Sprintf("Expand %s", testAppName)); err != nil {
		t.Fatalf("第二次折它：%v", err)
	}
	tt.Frame()
	if counted(tt, "网关接线") != 0 {
		t.Errorf("折掉的那一档下一帧又自己弹开了：Expanded=%v", nw.view.Expanded)
	}
}

// 分区那一层不只是多画一行，它改的是行身份：同一层目录在两档里各有一行，只有 Row.Key
// 说得清展开的是哪一行。这一条一旦接错（还拿库 ID 当键），两行会同开同塌，屏幕上就出现
// 「本家的篇站在别家那一档下面」这种指错路的画面——而那正是这一层要消除的误会。
func TestNoteTreePartitionsKeepTheirOwnRows(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, f := notes.NewFolder(notes.Library{Version: notes.Version}, "", "现场", now)
	lib, mine := notes.NewNote(lib, f.ID, now)
	lib = notes.SetTitle(lib, mine.ID, "本家的", now)
	lib = notes.SetAppSource(lib, mine.ID, testAppName, now)
	lib, theirs := notes.NewNote(lib, f.ID, now)
	lib = notes.SetTitle(lib, theirs.ID, "别家的", now)
	lib = notes.SetAppSource(lib, theirs.ID, "iotgo-modsim", now)
	openNoteStore(t, a, lib)

	// 只展开本家那一档。
	nw := newNoteWindow(a, View{Expanded: []string{notes.RowKey(testAppName, f.ID)}})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()
	if counted(tt, "iotgo-modsim") == 0 {
		t.Fatal("别家那一档没开出来：notes/ 下面那几层真目录得在树上露面")
	}
	if counted(tt, "本家的") == 0 {
		t.Error("展开本家那一档却看不见自己的篇")
	}
	if counted(tt, "别家的") != 0 {
		t.Error("只展开本家这一档，别家那一档的同名层不该跟着上来")
	}

	// 反过来只展开别家那一档：看见的就是别家那一篇。
	other := newNoteWindow(a, View{Expanded: []string{notes.RowKey("iotgo-modsim", f.ID)}})
	ott := ui.NewTester(other.notesView, 900, 600)
	ott.Frame()
	if counted(ott, "别家的") == 0 {
		t.Error("别家那一档展开后看不见它自己的篇")
	}
	if counted(ott, "本家的") != 0 {
		t.Error("本家那一档没展开，它的篇不该从别家那一档里钻出来")
	}
}

// 来源那一挡的下拉撤了：「谁写的」由分区那一层说。盘上 notes/ 下面一篇没挂的空目录
// 也要在树顶露面（那是文件管理器里明明看得见的一层），而带来源标签的那篇照常站在
// 自己那一档里、行尾还戴着来源那一枚——枚说的是标签，行说的是盘上，各讲各的。
func TestNoteTreeShowsDiskPartitionsWithoutSourceFilter(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, theirs := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, theirs.ID, "别家写的", now)
	lib = notes.SetAppSource(lib, theirs.ID, "iotgo-modsim", now)
	openNoteStore(t, a, lib)
	// 假装文件管理器里刚丢进来一个空目录：生产里这一步跟在读盘后，测试直接按闸门刷。
	if err := os.MkdirAll(filepath.Join(a.noteStoreRoot(), "notes", "iotgo-xt"), 0o700); err != nil {
		t.Fatal(err)
	}
	a.noteScanParts()

	nw := newNoteWindow(a, View{})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	// 下拉没了：屏幕上再没有「全部来源」那一个可点的东西。
	if err := tt.Click("All Sources"); err == nil {
		t.Error("the source filter is still on the toolbar")
	}
	for _, part := range []string{testAppName, "iotgo-modsim", "iotgo-xt"} {
		if counted(tt, part) == 0 {
			t.Errorf("the partition row %q is missing from the tree", part)
		}
	}
	if counted(tt, "别家写的") == 0 {
		t.Error("the note under that partition vanished with the filter")
	}
}

// 左边那一棵目录能折起来：折掉的那一段宽度是给正文上面那一排按钮的，而折起来时那一列
// 得整个撤掉——留一列看不见名字的空比没有更让人以为坏了。
func TestNoteTreeCollapseFoldsTheList(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "正在看的一篇", now)
	lib, two := notes.NewNote(lib, "", now)
	lib = notes.SetTitle(lib, two.ID, "只在树里的一篇", now)
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	if counted(tt, "只在树里的一篇") == 0 {
		t.Fatal("the tree does not list that note")
	}
	before, ok := tt.AccessNamed("Insert")
	if !ok {
		t.Fatal("the format row has no insert trigger to measure")
	}
	if err := tt.Click("Hide Folder List"); err != nil {
		t.Fatalf("the fold button is not reachable: %v", err)
	}
	tt.Frame()

	if !nw.view.NoTree {
		t.Errorf("folding the list did not write NoTree")
	}
	if n := counted(tt, "只在树里的一篇"); n != 0 {
		t.Errorf("the list is still on screen after it was folded: %d elements", n)
	}
	// 正文整块往左拿回了那一段宽度，那一排按钮的起点就是量它的尺。
	after, ok := tt.AccessNamed("Insert")
	if !ok || after.Bounds.X > before.Bounds.X-200 {
		t.Errorf("the text did not get its width back: %+v after %+v", after.Bounds, before.Bounds)
	}
	if err := tt.Click("Show Folder List"); err != nil {
		t.Fatalf("the unfold button is not reachable: %v", err)
	}
	tt.Frame()
	if counted(tt, "只在树里的一篇") == 0 {
		t.Errorf("the list did not come back")
	}
}

// 左边那一列的每一个名字旁边要说一声最后一次改它是什么时候：共享库里另一扇窗口（或另一
// 个 app）刚动过哪一篇，扫一眼就该看出来，而不是点开三四十篇去找。整串时刻挂在悬停上：光一
// 句「3 天前」算不出是哪一天。没有时间戳的那一行（迁移前落盘的那些）宁可不说，也不把
// 「公元 1 年」端上去。
func TestNoteTreeShowsWhenEdited(t *testing.T) {
	// 往前推三天再多让一分钟：视图那一句拿 c.Now() 算，掐着整 72 小时的话，算成 3 天还是
	// 2 天就只看这两行之间跑了多久。
	edited := time.Now().Add(-72*time.Hour - time.Minute)
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", edited)
	lib = notes.SetTitle(lib, one.ID, "三天前改的", edited)
	// 老库里的那一篇：直接塞进结构体，不走过闸门那几步，所以身上没有 Created/Updated 那两串。
	lib.Notes = append(lib.Notes, notes.Note{ID: "no-stamp", Title: "没时间的一篇"})
	openNoteStore(t, a, lib)

	nw := &Window{a: a}
	// timedTester 把表拨到此刻：行尾那句「3 days ago」拿 c.Now() 算，而 1.0 的 NewTester
	// 时钟从 1970 起走，不拨表的话三天前的戳在它眼里是「未来」，Ago 落进 just now 那一挡。
	tt, _ := timedTester(nw.notesView, 900, 600)
	tt.Frame()

	if !tt.HasText(fmt.Sprintf("%d days ago", 3)) {
		t.Errorf("the row says nothing about when it was last edited; screen text: %q", tt.Texts())
	}
	if tt.HasText("0001-") {
		t.Errorf("a note with no stamp got a year-one date pasted on it; screen text: %q", tt.Texts())
	}
}

// 一层层点箭头太慢，「把这一棵收干净」又没有一句说法：这两枚一次管整棵的按钮就为这件事。
// 展开那一下得钻到屏幕外的那些层——塌着的层根本没有行，按「这一帧看得见的行」补名单永远补
// 不到它们；折回那一下得把名单真清空，包括分区那一档，而且下一帧不能被 seedParts 顶回来
// （Parts 记着已经见过）。搜索态里两颗都灰：那时每一层是筛出来的形状，写回名单会让人一清空
// 搜索框就发现「我什么时候展开了这么多层」。
func TestNoteTreeExpandAndCollapseAll(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, outer := notes.NewFolder(notes.Library{Version: notes.Version}, "", "现场", now)
	lib, inner := notes.NewFolder(lib, outer.ID, "车间", now)
	lib, one := notes.NewNote(lib, inner.ID, now)
	lib = notes.SetTitle(lib, one.ID, "网关接线", now)
	lib = notes.SetAppSource(lib, one.ID, testAppName, now)
	openNoteStore(t, a, lib)

	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()
	// 起点得是「第二层还塌着」，否则测不出展开钻不钻得下去。
	if _, ok := tt.Find("车间"); ok {
		t.Fatal("第二层目录本来就开着，这一条要的是塌着的样子")
	}

	if err := tt.Click("Expand All"); err != nil {
		t.Fatalf("全部展开那一颗按不着：%v", err)
	}
	tt.Frame()
	for _, key := range []string{notes.PartitionKey(testAppName), notes.RowKey(testAppName, outer.ID), notes.RowKey(testAppName, inner.ID)} {
		if !slices.Contains(nw.view.Expanded, key) {
			t.Errorf("全部展开以后名单里少了 %q：%v", key, nw.view.Expanded)
		}
	}
	if _, ok := tt.Find("网关接线"); !ok {
		t.Errorf("全部展开以后那一篇还是没上屏：%q", tt.Texts())
	}

	if err := tt.Click("Collapse All"); err != nil {
		t.Fatalf("全部折回那一颗按不着：%v", err)
	}
	tt.Frame()
	if len(nw.view.Expanded) != 0 {
		t.Errorf("全部折回以后名单还剩 %v，要的是清空", nw.view.Expanded)
	}
	if _, ok := tt.Find("网关接线"); ok {
		t.Error("全部折回以后那一篇还看得见，那一层根本没关上")
	}
	// 再走一帧：分区那一档不能被 seedParts 当「新见的」再顶开。
	tt.Frame()
	if len(nw.view.Expanded) != 0 {
		t.Errorf("折完下一帧分区那一档又被顶开了：%v", nw.view.Expanded)
	}

	nw.view.Query = "网关"
	// 程序化改搜索串也要推一格 rev：1.0 的视图不重装配，不推的话按钮还是搜索态之前的旧脸。
	a.redraw()
	tt.Frame()
	for _, name := range []string{"Expand All", "Collapse All"} {
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("搜索态里 %q 从屏幕上没了，要的是灰着还在", name)
		}
		if !info.Disabled {
			t.Errorf("搜索态里 %q 还答得动", name)
		}
	}
}

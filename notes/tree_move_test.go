package notes

import (
	"slices"
	"strings"
	"testing"
)

// TestFolderPathAndWithin 说的是导出层级路径与判断祖先后代这两件事：环必须自己停，
// 因为一旦不停，删一个文件夹就是永远转不完的圈。
func TestFolderPathAndWithin(t *testing.T) {
	lib := treeFixture()
	if path, ok := FolderPath(lib, "f2"); !ok || path != "机房/A 排" {
		t.Fatalf("路径不对：%q %v", path, ok)
	}
	if path, ok := FolderPath(lib, ""); !ok || path != "" {
		t.Fatalf("根是一个空路径：%q %v", path, ok)
	}
	if _, ok := FolderPath(lib, "gone"); ok {
		t.Fatal("不存在的文件夹要报没有路径，而不是半截路径")
	}
	if !FolderWithin(lib, "f2", "f1") || FolderWithin(lib, "f1", "f2") {
		t.Fatal("祖先后代判反了")
	}
	if !FolderWithin(lib, "f1", "f1") {
		t.Fatal("自己算在自己的链里，删文件夹那一挡要用这个判据")
	}
	cycle := Library{Version: Version, Folders: []Folder{{ID: "a", Parent: "b"}, {ID: "b", Parent: "a"}}}
	if _, ok := FolderPath(cycle, "a"); ok {
		t.Fatal("成环的父链要报 false")
	}
	if FolderWithin(cycle, "a", "gone") {
		t.Fatal("父链走到读不通的那一步就该停，而不是说谁都在谁之下")
	}
}

// TestMoveNoteInserts 钉 motty 那套插入排序：拿目标的序号插进去，同层里序号 >= 它
// 的全体 +1。序号一旦复用，两次拖放就会撞成同一个 Order，屏幕上的落点当场变卦。
func TestMoveNoteInserts(t *testing.T) {
	lib := Library{Version: Version, Notes: []Note{
		{ID: "a", Title: "A", Order: 0},
		{ID: "b", Title: "B", Order: 1},
		{ID: "c", Title: "C", Order: 2},
	}}
	moved, ok := MoveNote(lib, "c", SameFolder, "b", false)
	if !ok {
		t.Fatal("同层挪动该成立")
	}
	if got := labels(Flatten(moved, TreeOptions{})); !slices.Equal(got, []string{"A", "C", "B"}) {
		t.Fatalf("落点不对：%v", got)
	}
	if n, _ := moved.NoteByID("b"); n.Order != 2 {
		t.Fatalf("被压过去的那一条序号该 +1：%d", n.Order)
	}
	// 挪到末尾：取层内最大 +1，不动别人的序号。
	last, ok := MoveNote(moved, "a", SameFolder, "", false)
	if !ok {
		t.Fatal("挪到末尾该成立")
	}
	if got := labels(Flatten(last, TreeOptions{})); !slices.Equal(got, []string{"C", "B", "A"}) {
		t.Fatalf("挪到末尾不对：%v", got)
	}
	// 挪进文件夹：拿另一个层里那一篇当落点，连着换层，序号按目标层重发。
	withFolder := Library{Version: Version,
		Folders: []Folder{{ID: "f", Name: "F"}},
		Notes: []Note{
			{ID: "a", Title: "A", Order: 0},
			{ID: "b", Title: "B", Folder: "f", Order: 0},
			{ID: "c", Title: "C", Folder: "f", Order: 1},
		}}
	inFolder, ok := MoveNote(withFolder, "a", "f", "c", false)
	if !ok {
		t.Fatal("换层该成立")
	}
	if n, _ := inFolder.NoteByID("a"); n.Folder != "f" || n.Order != 1 {
		t.Fatalf("要插进 c 那一个位置：%#v", n)
	}
	if n, _ := inFolder.NoteByID("c"); n.Order != 2 {
		t.Fatalf("被压过去的 c 该 +1：%d", n.Order)
	}
	if _, ok := MoveNote(withFolder, "a", "f", "不存在", false); ok {
		t.Fatal("认不出落点要拒而不是默默插到末尾")
	}
	if _, ok := MoveNote(withFolder, "a", "不存在", "", false); ok {
		t.Fatal("认不出目标层要拒，而不是把人那一篇抖到根上")
	}
	// 提到根上：空串就是根（与 SameFolder 那个「留在原层」的记号各管一头），
	// 而拖到列表顶部那个空白处正是人最常用的那一下。
	up, ok := MoveNote(withFolder, "b", "", "", false)
	if !ok {
		t.Fatal("把笔记从文件夹里提回根上该成立")
	}
	if n, _ := up.NoteByID("b"); n.Folder != "" {
		t.Fatalf("该落在根上：%q", n.Folder)
	}
}

// TestMoveNoteRefusesFilteredSort 是筛选态那一挡：屏幕上只剩命中那几行，此时按看见
// 的相邻关系写回的 Order 是错的。motty 同样直接拒，而且不报错——重排在筛选态里不是
// 坏了，是不成立。
func TestMoveNoteRefusesFilteredSort(t *testing.T) {
	lib := Library{Version: Version, Notes: []Note{{ID: "a", Order: 0}, {ID: "b", Order: 1}}}
	if _, ok := MoveNote(lib, "b", SameFolder, "a", true); ok {
		t.Fatal("筛选态里挪动必须被拒")
	}
	if _, ok := MoveFolder(lib, "a", SameFolder, "b", true); ok {
		t.Fatal("文件夹那一层同理")
	}
}

// TestMoveFolderIntoOwnSubtree 钉那一刀：把文件夹塞进自己的子孙里（或塞进自己
// 身上），整棵树就没有根了，必须在写之前拒。
func TestMoveFolderIntoOwnSubtree(t *testing.T) {
	lib := treeFixture()
	if _, ok := MoveFolder(lib, "f1", SameFolder, "deep", false); ok {
		// deep 是笔记不是文件夹：认不出目标，本来就该拒。
		t.Fatal("拿一篇笔记当落点要拒")
	}
	cycle := Library{Version: Version, Folders: []Folder{
		{ID: "a", Name: "A"},
		{ID: "b", Name: "B", Parent: "a"},
		{ID: "c", Name: "C", Parent: "b"},
	}}
	if _, ok := MoveFolder(cycle, "a", "c", "", false); ok {
		t.Fatal("把 a 挪进自己的孙子之下要拒")
	}
	if _, ok := MoveFolder(cycle, "a", "b", "", false); ok {
		t.Fatal("把 a 挪进自己身上（b 的父就是 a）也要拒")
	}
	if _, ok := MoveFolder(cycle, "a", "a", "", false); ok {
		t.Fatal("把自己当目标层也要拒")
	}
	// 反过来：把孙子提到根上成一事也不成环。
	if next, ok := MoveFolder(cycle, "c", "", "", false); !ok || next.Folders[2].Parent != "" {
		t.Fatalf("往上提不该被误拒：%v %#v", ok, next)
	}
}

// TestRemoveFolderBothWays 是删文件夹那两档：只删这一层要把孩子上移一层，连累全部
// 就整棵摘掉。上移时不许把笔记也一起删了——那是人的东西，不是文件夹的。
func TestRemoveFolderBothWays(t *testing.T) {
	lib := treeFixture()
	only := RemoveFolder(lib, "f1", false, testNow)
	if _, ok := only.FolderByID("f2"); !ok {
		t.Fatal("子文件夹该活着")
	}
	if f, _ := only.FolderByID("f2"); f.Parent != "" {
		t.Fatal("子文件夹该上移一层")
	}
	for _, id := range []string{"pin", "plain", "deep"} {
		n, ok := only.NoteByID(id)
		if !ok {
			t.Fatalf("上移一层不该丢笔记：%q", id)
		}
		if id != "deep" && n.Folder != "" {
			t.Fatalf("%q 该被提到根上：%q", id, n.Folder)
		}
	}
	if err := Validate(only); err != nil {
		t.Fatalf("上移后的库读不回来：%v", err)
	}
	all := RemoveFolder(lib, "f1", true, testNow)
	if _, ok := all.FolderByID("f2"); ok {
		t.Fatal("连累全部时子文件夹要一起没")
	}
	for _, id := range []string{"pin", "plain", "deep"} {
		if _, ok := all.NoteByID(id); ok {
			t.Fatalf("整棵摘掉时里面的笔记要一起没：%q", id)
		}
	}
	if _, ok := all.NoteByID("root"); !ok {
		t.Fatal("根上的那篇不该被牵连")
	}
	if _, ok := all.NoteByID("hidden"); !ok {
		t.Fatal("另一个文件夹里的笔记不该被牵连")
	}
	if err := Validate(all); err != nil {
		t.Fatalf("摘掉整棵后库读不回来：%v", err)
	}
}

// TestFlattenSurvivesCycle 是那份「数据被别人写坏了」的现实：父链成环时列不出那一支，
// 但也绝不卡住——界面画不出来比少画一行严重得多。
func TestFlattenSurvivesCycle(t *testing.T) {
	lib := Library{
		Version: Version,
		Folders: []Folder{{ID: "a", Name: "A", Parent: "b"}, {ID: "b", Name: "B", Parent: "a"}},
		Notes:   []Note{{ID: "n", Title: "根上的", Order: 0}},
	}
	rows := Flatten(lib, TreeOptions{})
	if len(rows) != 1 || rows[0].Label != "根上的" {
		t.Fatalf("环里那一支该被跳过而不是拖住整棵树：%v", labels(rows))
	}
	if strings.Contains(strings.Join(labels(rows), "|"), "A") {
		t.Fatal("环里看不见根的文件夹不该上屏")
	}
}

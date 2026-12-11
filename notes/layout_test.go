package notes

// 这一支只管「一篇站在 notes/ 下面哪一层」：app 分区与左栏目录链拼出来的那段路径。
// 路径派生只有一处（Layout.DirRel），但错起来是三个地方各错各的——改标题的重命名、
// 附件夹、孤儿扫描，而每一种都只表现为「图片不见了」或「这篇又成了孤儿」。

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDirRelStacksAppThenFolder 钉那段路径的层序：notes/ → 分区 → 目录链 → 文件名。
// 层序写死在这里，是因为文件管理器里人眼睛看到的就是这个顺序，换一次就得重讲一遍规矩。
func TestDirRelStacksAppThenFolder(t *testing.T) {
	l := Layout{App: "iotgo-modbus", Folder: "现场/机房"}
	got := l.DirRel()
	if got != "notes/iotgo-modbus/现场/机房" {
		t.Fatalf("目录段不对：%q", got)
	}
	if empty := (Layout{}).DirRel(); empty != NotesDirName {
		t.Errorf("零值布局该退回老形状 notes/，实际：%q", empty)
	}
	// 走出库根的那两段必须掉出去：一个 ".." 混进目录链，删一篇就能删到邻居。
	// 掉出去的是那一段本身，它上头的合法层照留——一层凭空消失比整条路径作废好收拾。
	esc := Layout{App: "..", Folder: "a/../b/./c"}
	if got := esc.DirRel(); got != NotesDirName+"/a/b/c" {
		t.Errorf("越界段没被丢掉：%q", got)
	}
	// 空段与纯空白的层名不算一层：目录不许叫 "Untitled"，那是界面上的占位串。
	if got := (Layout{Folder: " /  / "}).DirRel(); got != NotesDirName {
		t.Errorf("空白目录名洗出了一层目录：%q", got)
	}
}

// TestPersistFilesWritesUnderAppAndFolder 钉整条落盘路：一篇挂着来源标签、站在两层
// 目录下的笔记，它的 .md 要真出现在那个位置上——分区认标签而不是认「现在打开着的 app」，
// 否则共享库里几个 app 的笔记会互相把对方搬进自己分区。
func TestPersistFilesWritesUnderAppAndFolder(t *testing.T) {
	root := t.TempDir()
	s := NewStore(root, "iotgo-modbus")
	lib, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	lib, work := NewFolder(lib, "", "现场", testNow)
	lib, deep := NewFolder(lib, work.ID, "机房 A", testNow)
	lib, one := NewNote(lib, deep.ID, testNow)
	lib = SetTitle(lib, one.ID, "端口清单", testNow)
	lib = SetBody(lib, one.ID, "10.0.0.8 用 502", testNow)
	lib = SetAppSource(lib, one.ID, "iotgo-xt", testNow)
	saved, err := s.Save(lib)
	if err != nil {
		t.Fatal(err)
	}
	n, ok := saved.NoteByID(one.ID)
	if !ok {
		t.Fatal("那一篇没存进库")
	}
	want := "notes/iotgo-xt/现场/机房 A/" + NoteFileName("端口清单", one.ID)
	if n.External != want {
		t.Fatalf("路径没按分区与目录链派生：%q，要 %q", n.External, want)
	}
	if _, err := os.Stat(absUnder(root, n.External)); err != nil {
		t.Fatalf("盘上那个位置没有文件：%v", err)
	}
	// 老形状那一层不该被顺手建出来：一篇都不会落在 notes/ 顶层。
	if _, err := os.Stat(filepath.Join(root, NotesDirName, NoteFileName("端口清单", one.ID))); !os.IsNotExist(err) {
		t.Error("notes/ 顶层多出了一支同样的文件")
	}
}

// TestLayoutOfKeepsThePartitionItAlreadyHas 钉「换 app 打开不搬家」：文件已经在某个
// 分区里，路径就是「这是谁写的」最硬的凭据，比标签与当前 app 都硬。松掉这一条的现场
// 是两个 app 轮流开一次，笔记就在两个目录之间来回搬，而每一趟都要重写正文里的附件引用。
func TestLayoutOfKeepsThePartitionItAlreadyHas(t *testing.T) {
	// 盘上已在 xt 分区：本 app 是 modbus，也不许改。
	n := Note{External: "notes/iotgo-xt/端口清单-aabbccdd.md"}
	if got := LayoutOf(Library{}, "iotgo-modbus", n).App; got != "iotgo-xt" {
		t.Errorf("换 app 打开要把分区改成 %q", got)
	}
	// 还没落盘的一篇才轮到来源标签。
	tagged := Note{Tags: []string{EncodeAppTag("iotgo-xt")}}
	if got := LayoutOf(Library{}, "iotgo-modbus", tagged).App; got != "iotgo-xt" {
		t.Errorf("分区该认来源标签，实际：%q", got)
	}
	// 两样都没有才认当前 app；连当前 app 也不知道（算式单测）就留在顶层。
	plain := LayoutOf(Library{}, "iotgo-modbus", Note{})
	if plain.App != "iotgo-modbus" {
		t.Errorf("无标签的一篇该落进本 app 的分区，实际：%q", plain.App)
	}
	if got := (LayoutOf(Library{}, "", Note{})).DirRel(); got != NotesDirName {
		t.Errorf("说不出 app 时退回老形状，实际：%q", got)
	}
	// notes/ 下面第一层就是 .md（老库那支躺平的）也不算分区。
	if got := LayoutOf(Library{}, "iotgo-modbus", Note{External: "notes/躺平-aabbccdd.md"}).App; got != "iotgo-modbus" {
		t.Errorf("把老库的文件名当成了分区名：%q", got)
	}
	// 第一层是左栏目录（链上的第一层）时也不算分区：把它当分区，本 app 下一次保存就会
	// 在人家外面再套一层自己的名，而这一变要连着改标题路径、搬附件夹、改写正文引用。
	lib, work := NewFolder(Library{}, "", "现场", testNow)
	inFolder := Note{Folder: work.ID, External: "notes/现场/端口清单-aabbccdd.md"}
	if got := LayoutOf(lib, "iotgo-modbus", inFolder).DirRel(); got != "notes/iotgo-modbus/现场" {
		t.Errorf("把左栏目录当成了分区段：%q", got)
	}
	// 分区与链同时在场时，第一段仍是分区。
	partitioned := Note{Folder: work.ID, External: "notes/iotgo-xt/现场/端口清单-aabbccdd.md"}
	if got := LayoutOf(lib, "iotgo-modbus", partitioned).App; got != "iotgo-xt" {
		t.Errorf("目录链在场就不认分区了：%q", got)
	}
}

// TestDiskPartitionsListsFirstLevelDirs 钉盘上名单只收「能当分区段的第一层目录」：文件
// 不收（notes/ 顶层那支躺平的 .md 不是分区），点开头的与 *.assets 不收（那是恢复副本与
// 附件夹的地盘），洗不动的名字不收（两头都对不上号）。没有库根与 notes/ 没建都回空串，
// 不许 panic——调用方把这一步当成读盘时的一次缓存刷新，不是必须成功的动作。
func TestDiskPartitionsListsFirstLevelDirs(t *testing.T) {
	if got := DiskPartitions(""); got != nil {
		t.Errorf("没有库根要给空：%v", got)
	}
	root := t.TempDir()
	if got := DiskPartitions(root); got != nil {
		t.Errorf("notes/ 还没建要给空：%v", got)
	}
	for _, dir := range []string{"iotgo-b", "iotgo-a", ".recovery-stuff", "文稿-12345678.assets"} {
		if err := os.MkdirAll(filepath.Join(root, NotesDirName, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, NotesDirName, "躺平.md"), []byte("# 老的\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := DiskPartitions(root)
	if len(got) != 2 || got[0] != "iotgo-a" || got[1] != "iotgo-b" {
		t.Fatalf("名单不对：%v", got)
	}
}

// TestLoadRelocatesTheOldShape 钉「打开一次老库就把正文搬齐」：老形状那批平摊在 notes/
// 顶层的 .md，只靠改标题时才惰性搬家，共享库里就会长期半新半旧。这一趟必须在启动读库时
// 自己走完，而且附件夹与正文里那句引用一起跟着走。
func TestLoadRelocatesTheOldShape(t *testing.T) {
	root := t.TempDir()
	// 先拿一个「说不出 app 名」的库把老形状落盘：那就是本改动之前写下的那一本。
	flat := NewStore(root, "")
	lib, err := flat.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	lib, one := NewNote(lib, "", testNow)
	lib = SetTitle(lib, one.ID, "端口清单", testNow)
	lib = SetBody(lib, one.ID, "10.0.0.8 用 502", testNow)
	lib, err = flat.Save(lib)
	if err != nil {
		t.Fatal(err)
	}
	old, _ := lib.NoteByID(one.ID)
	if !strings.HasPrefix(old.External, NotesDirName+"/") || strings.Count(old.External, "/") != 1 {
		t.Fatalf("准备现场时就不是老形状：%q", old.External)
	}
	// 附一张图：搬家搬的不只是 .md，附件夹与正文里那句裸相对引用得一起到新区。
	ref, err := SaveImage(root, lib, "", "端口清单", one.ID, encodePNG(t, 40, 30))
	if err != nil {
		t.Fatal(err)
	}
	lib = SetBody(lib, one.ID, "10.0.0.8 用 502\n\n"+ref, testNow)
	if _, err := flat.Save(lib); err != nil {
		t.Fatal(err)
	}

	after := NewStore(root, "iotgo-modbus")
	relocated, err := after.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	n, ok := relocated.NoteByID(one.ID)
	if !ok {
		t.Fatal("搬家把那一篇搬没了")
	}
	want := "notes/iotgo-modbus/" + NoteFileName("端口清单", one.ID)
	if n.External != want {
		t.Fatalf("启动这一趟没把它搬进分区：%q，要 %q", n.External, want)
	}
	if _, err := os.Stat(absUnder(root, want)); err != nil {
		t.Fatalf("新位置没有文件：%v", err)
	}
	if _, err := os.Stat(absUnder(root, old.External)); !os.IsNotExist(err) {
		t.Error("老位置还留着一份")
	}
	assetsNew := strings.TrimSuffix(want, ".md") + AssetsSuffix
	if _, err := os.Stat(absUnder(root, assetsNew)); err != nil {
		t.Fatalf("附件夹没跟着搬进分区：%v", err)
	}
	if _, err := os.Stat(absUnder(root, strings.TrimSuffix(old.External, ".md")+AssetsSuffix)); !os.IsNotExist(err) {
		t.Error("老附件夹还留在 notes/ 顶层")
	}
	body, err := os.ReadFile(absUnder(root, want))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), ref) {
		t.Errorf("搬家把正文里那句引用改没了：%s", body)
	}
	// 搬完再开一次不该又跑一趟：needsRelocate 得变成否，否则每次启动都白写一遍索引。
	third := NewStore(root, "iotgo-modbus")
	again, err := third.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := again.NoteByID(one.ID); got.External != want {
		t.Errorf("第二趟把它挪去了别处：%q", got.External)
	}
}

// TestRenameFolderMovesTheFilesOnDisk 钉「左栏目录就是盘上目录」：改一层名字，那一层
// 里的 .md 与附件夹要跟着挪过去，正文里那句相对引用还指得着同一支文件。复用改标题那条
// 重命名通道是有意为之——两条路各搬一次早晚会在中间留下半个目录。
func TestRenameFolderMovesTheFilesOnDisk(t *testing.T) {
	root := t.TempDir()
	s := NewStore(root, "iotgo-modbus")
	lib, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	lib, work := NewFolder(lib, "", "现场", testNow)
	lib, one := NewNote(lib, work.ID, testNow)
	lib = SetTitle(lib, one.ID, "端口清单", testNow)
	lib = SetBody(lib, one.ID, "10.0.0.8 用 502", testNow)
	lib, err = s.Save(lib)
	if err != nil {
		t.Fatal(err)
	}
	saved, _ := lib.NoteByID(one.ID)
	oldRel := saved.External
	if !strings.Contains(oldRel, "/现场/") {
		t.Fatalf("准备现场时就没挂上目录：%q", oldRel)
	}
	// 附一张图：它跟着 .md 走，而正文里写的是它的目录名。
	ref, err := SaveImage(root, lib, "iotgo-modbus", "端口清单", one.ID, encodePNG(t, 40, 30))
	if err != nil {
		t.Fatal(err)
	}
	lib = SetBody(lib, one.ID, "10.0.0.8 用 502\n\n"+ref, testNow)
	lib = RenameFolder(lib, work.ID, "机房")
	after, err := s.Save(lib)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := after.NoteByID(one.ID)
	if !strings.Contains(n.External, "/机房/") {
		t.Fatalf("改了目录名，路径还指着老那层：%q", n.External)
	}
	if _, err := os.Stat(absUnder(root, n.External)); err != nil {
		t.Fatalf("新位置没有文件：%v", err)
	}
	if _, err := os.Stat(absUnder(root, oldRel)); !os.IsNotExist(err) {
		t.Error("老位置还留着一份，改一次名字盘上就多一篇")
	}
	// 附件夹跟着挪，且正文里那句引用还能解出文件（引用只写基名，不写路径）。
	assets := strings.TrimSuffix(n.External, ".md") + AssetsSuffix
	dir, name := filepath.Split(filepath.FromSlash(assets))
	if _, err := os.Stat(filepath.Join(root, dir, name)); err != nil {
		t.Fatalf("附件夹没跟着目录挪：%v", err)
	}
	body, err := os.ReadFile(absUnder(root, n.External))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), ref) {
		t.Errorf("正文里那句引用被改坏了：%s", body)
	}
}

// TestFolderDirsFollowTheTree 钉「建一层就有一条目录、改名就换条、删掉就收掉壳」，而且
// 空目录也要在场：左栏建好一层而盘上没有那个目录，人就没办法在文件管理器里把 .md 直接
// 丢进去——「左栏目录就是盘上目录」说的是双向。
func TestFolderDirsFollowTheTree(t *testing.T) {
	root := t.TempDir()
	s := NewStore(root, "iotgo-modbus")
	lib, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	lib, work := NewFolder(lib, "", "现场", testNow)
	lib, _ = NewFolder(lib, work.ID, "机房 A", testNow)
	if _, err := s.Save(lib); err != nil { // 一篇都没有，只有两层空目录
		t.Fatal(err)
	}
	if _, err := os.Stat(absUnder(root, "notes/iotgo-modbus/现场/机房 A")); err != nil {
		t.Fatalf("空目录没在盘上立起来：%v", err)
	}
	lib = RenameFolder(lib, work.ID, "车间")
	if _, err := s.Save(lib); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(absUnder(root, "notes/iotgo-modbus/车间/机房 A")); err != nil {
		t.Fatalf("改名后新那层不在：%v", err)
	}
	if _, err := os.Stat(absUnder(root, "notes/iotgo-modbus/现场")); !os.IsNotExist(err) {
		t.Error("老那层的空壳还留着")
	}
	lib = RemoveFolder(lib, work.ID, true, testNow)
	if _, err := s.Save(lib); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(absUnder(root, "notes/iotgo-modbus/车间")); !os.IsNotExist(err) {
		t.Error("删了层，盘上的壳没收（连子层一起该走）")
	}
	// 分区那一层是根，不是左栏的层：目录删光也不该把人家收掉，否则下一笔保存又要重建。
	if _, err := os.Stat(absUnder(root, "notes/iotgo-modbus")); err != nil {
		t.Errorf("分区那层被收掉了：%v", err)
	}
}

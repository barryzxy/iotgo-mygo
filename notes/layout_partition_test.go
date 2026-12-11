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

// TestSetPartitionMovesTheNoteToAnotherPartition 钉「拖进另一档分区」这一趟真的落到了
// 磁盘上：路径那一段与来源标签一起换，.md 连附件夹一起挪走，老位置不留一份。留一份就是
// 下一次扫孤儿又收出一篇同样的笔记（孤儿扫描认的是「没被索引引用的 .md」），而人看到的
// 现场是「拖了一下怎么多出一篇」。
func TestSetPartitionMovesTheNoteToAnotherPartition(t *testing.T) {
	root := t.TempDir()
	s := NewStore(root, "iotgo-x")
	lib, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	lib, work := NewFolder(lib, "", "现场", testNow)
	lib, one := NewNote(lib, work.ID, testNow)
	lib = SetTitle(lib, one.ID, "端口清单", testNow)
	lib = SetBody(lib, one.ID, "10.0.0.8 用 502", testNow)
	if lib, err = s.Save(lib); err != nil {
		t.Fatal(err)
	}
	from, _ := lib.NoteByID(one.ID)
	ref, err := SaveImage(root, lib, "iotgo-x", "端口清单", one.ID, encodePNG(t, 40, 30))
	if err != nil {
		t.Fatal(err)
	}
	lib = SetBody(lib, one.ID, "10.0.0.8 用 502\n\n"+ref, testNow)

	next, ok := SetPartition(lib, one.ID, "iotgo-y", testNow)
	if !ok {
		t.Fatal("换分区被拒了")
	}
	if got := next.Notes[0]; got.External == from.External {
		t.Fatalf("索引里那一段路径没改：%q", got.External)
	}
	saved, err := s.Save(next)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := saved.NoteByID(one.ID)
	want := "notes/iotgo-y/现场/" + NoteFileName("端口清单", one.ID)
	if n.External != want {
		t.Fatalf("路径没跟着分区走：%q，要 %q", n.External, want)
	}
	if got := AppTagOf(n.Tags); got != "iotgo-y" {
		t.Errorf("来源标签还停在 %q，树与文件管理器会各说一套", got)
	}
	if _, err := os.Stat(absUnder(root, want)); err != nil {
		t.Fatalf("新位置没有文件：%v", err)
	}
	if _, err := os.Stat(absUnder(root, from.External)); !os.IsNotExist(err) {
		t.Error("老位置留着一份，下一趟会被孤儿扫描再收一篇")
	}
	if _, err := os.Stat(absUnder(root, strings.TrimSuffix(want, ".md")+AssetsSuffix)); err != nil {
		t.Fatalf("附件夹没跟着挪：%v", err)
	}
	if len(saved.Notes) != 1 {
		t.Errorf("库里多出了一篇：%#v", saved.Notes)
	}
	body, err := os.ReadFile(absUnder(root, want))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), ref) {
		t.Errorf("正文里那句引用被改坏了：%s", body)
	}
	// 再开一次该稳在新区：分区判据认的是盘上那一段，而那一段已经是 iotgo-y。
	again := NewStore(root, "iotgo-x")
	reopened, err := again.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := reopened.NoteByID(one.ID); got.External != want {
		t.Errorf("重开一次又把它挪去了别处：%q", got.External)
	}
}

// TestSetPartitionRefuses 钉那几种「不该动」的输入：库里没这一篇、目标名洗不成目录段、
// 本来就站在那一档、目标其实是左栏目录落成的那层。误放手的代价是白搬一次家（连带附件夹
// 与正文引用），而「目标就是左栏目录那一层」还会在人家外面再套一层名。
func TestSetPartitionRefuses(t *testing.T) {
	lib, work := NewFolder(Library{}, "", "现场", testNow)
	lib, one := NewNote(lib, work.ID, testNow)
	lib = SetAppSource(lib, one.ID, "iotgo-x", testNow)
	// 盘上已在 iotgo-x 分区、里面还有一层左栏目录。
	at := lib.Clone()
	at.Notes[0].External = "notes/iotgo-x/现场/端口清单-aabbccdd.md"
	// 第一段是左栏目录落成的那层（不是分区段），来源标签认的是 iotgo-x。
	inside := lib.Clone()
	inside.Notes[0].External = "notes/现场/端口清单-aabbccdd.md"

	for _, tc := range []struct {
		what, noteID, part string
		lib                Library
	}{
		{"没有这一篇", "gone", "iotgo-y", at},
		{"空名", one.ID, "", at},
		{"洗不成的名", one.ID, "..", at},
		{"已经在那一档", one.ID, "iotgo-x", at},
		{"目标是左栏目录那层", one.ID, "现场", at},
		{"盘上那段不是分区时按标签算", one.ID, "iotgo-x", inside},
	} {
		if got, ok := SetPartition(tc.lib, tc.noteID, tc.part, testNow); ok {
			t.Errorf("%s：SetPartition 说可以，路径成了 %q", tc.what, got.Notes[0].External)
		}
	}
}

// TestSetPartitionOnTheOldShape 钉躺在 notes/ 顶层的那一支（老库形状，没有分区段）：索引
// 里那一段路径没得改，改的是来源标签，搬家交给保存那一步原有的派生值比对。这一支要是不
// 搬，就等于「老库的笔记拖了不动，新建的拖了就动」——同一件事两种结果。
func TestSetPartitionOnTheOldShape(t *testing.T) {
	root := t.TempDir()
	s := NewStore(root, "")
	lib, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	lib, one := NewNote(lib, "", testNow)
	lib = SetTitle(lib, one.ID, "端口清单", testNow)
	lib = SetBody(lib, one.ID, "从文件管理器丢进来的", testNow)
	if lib, err = s.Save(lib); err != nil {
		t.Fatal(err)
	}
	from, _ := lib.NoteByID(one.ID)
	next, ok := SetPartition(lib, one.ID, "iotgo-y", testNow)
	if !ok {
		t.Fatal("老形状的一篇该能换分区")
	}
	if got := next.Notes[0]; got.External != from.External {
		t.Errorf("那一段路径本来不存在，不该被凭空写出来：%q", got.External)
	}
	saved, err := s.Save(next)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := saved.NoteByID(one.ID)
	want := "notes/iotgo-y/" + NoteFileName("端口清单", one.ID)
	if n.External != want {
		t.Fatalf("保存没把它搬进新分区：%q", n.External)
	}
	if _, err := os.Stat(absUnder(root, want)); err != nil {
		t.Fatalf("新位置没有文件：%v", err)
	}
	if _, err := os.Stat(absUnder(root, from.External)); !os.IsNotExist(err) {
		t.Error("老位置还留着一份")
	}
}

// TestSetPartitionKeepsReadOnlyNoteInPlace 钉只读的一篇拖了不搬：索引里的路径退回基准那句，
// 并且说一句「这篇是只读的」。改索引而不改盘，两边就从此各说一套，比挪不动更难收拾。
func TestSetPartitionKeepsReadOnlyNoteInPlace(t *testing.T) {
	root := t.TempDir()
	s := NewStore(root, "iotgo-x")
	lib, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	lib, one := NewNote(lib, "", testNow)
	lib = SetTitle(lib, one.ID, "端口清单", testNow)
	lib = SetBody(lib, one.ID, "别人守着的一篇", testNow)
	if lib, err = s.Save(lib); err != nil {
		t.Fatal(err)
	}
	from, _ := lib.NoteByID(one.ID)
	forceReadOnly(t, absUnder(root, from.External))

	next, ok := SetPartition(lib, one.ID, "iotgo-y", testNow)
	if !ok {
		t.Fatal("该让它试一次，挪不挪得成是磁盘的话")
	}
	saved, err := s.Save(next)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := saved.NoteByID(one.ID)
	if n.External != from.External {
		t.Errorf("索引说搬去了 %q，盘上那份还叫 %q", n.External, from.External)
	}
	if _, err := os.Stat(absUnder(root, from.External)); err != nil {
		t.Errorf("老位置那份被挪走了：%v", err)
	}
	if ev := s.TakeEvents(); len(ev.ReadOnly) != 1 || ev.ReadOnly[0] != from.External {
		t.Errorf("Events.ReadOnly = %v，想要一条 %q", ev.ReadOnly, from.External)
	}
}

// TestOrphanImportIsRecursive 钉 notes/ 下面各层丢进来的 .md 都扫得到，而且盘上那几层
// 目录会落成左栏的层。只扫 notes/ 顶层等于「在左栏建好目录、把 .md 丢进去，笔记本里
// 看不见它」；而扫到了却不挂层，下一次保存就把它搬出那一层，盘上留下的空壳下一轮又会被
// 当成新目录再收一次。
func TestOrphanImportIsRecursive(t *testing.T) {
	root := t.TempDir()
	s := NewStore(root, "iotgo-modbus")
	if _, err := s.Load(Migration{}); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "notes", "iotgo-modbus", "现场", "机房 A")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "手放的-12345678.md"), []byte("# 手放的\n\n从文件管理器拷进来"), 0o644); err != nil {
		t.Fatal(err)
	}
	// 附件夹与别的 app 的分区都不该被扫成正文。
	assets := filepath.Join(dir, "另一篇-87654321.assets")
	if err := os.MkdirAll(assets, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assets, "readme.md"), []byte("# 不是正文"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := s.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Notes) != 1 {
		t.Fatalf("深层的孤儿没扫进来：%#v", got.Notes)
	}
	one := got.Notes[0]
	if one.Title != "手放的" {
		t.Fatalf("扫进来的是另一篇：%q", one.Title)
	}
	f, ok := got.FolderByID(one.Folder)
	if !ok || f.Name != "机房 A" {
		t.Fatalf("孤儿没挂到盘上那层目录：%#v", got.Folders)
	}
	parent, ok := got.FolderByID(f.Parent)
	if !ok || parent.Name != "现场" || parent.Parent != "" {
		t.Fatalf("目录链少了一层：%#v", got.Folders)
	}
	// 收编时顺手把名字洗成规范形，但那一层目录得留着：路径仍是 notes/<分区>/现场/机房 A/。
	if !strings.HasPrefix(one.External, "notes/iotgo-modbus/现场/机房 A/") {
		t.Errorf("规范形把孤儿搬出了它那层目录：%q", one.External)
	}
}

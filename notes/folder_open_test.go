package notes

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestScanAndCopyFolderInto(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "one.md"), []byte("# One\n\nbody one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(src, "sub")
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "two.md"), []byte("# Two\n\nbody two\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	docs, truncated, err := ScanFolderDocs(src)
	if err != nil {
		t.Fatal(err)
	}
	if truncated || len(docs) != 2 {
		t.Fatalf("got %d docs truncated=%v", len(docs), truncated)
	}

	libRoot := t.TempDir()
	lib := Library{Version: Version}
	now := time.Now()
	next, res, err := CopyFolderInto(lib, libRoot, "iotgo-test", src, docs, false, now)
	if err != nil {
		t.Fatal(err)
	}
	if res.Count != 2 || res.FolderID == "" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if len(next.Notes) != 2 || len(next.Folders) < 1 {
		t.Fatalf("library shape: notes=%d folders=%d", len(next.Notes), len(next.Folders))
	}
}

func TestMountFolderIntoKeepsOrigin(t *testing.T) {
	src := t.TempDir()
	path := filepath.Join(src, "mounted.md")
	if err := os.WriteFile(path, []byte("# Mounted\n\nkeep me\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	docs, _, err := ScanFolderDocs(src)
	if err != nil {
		t.Fatal(err)
	}
	lib, res, err := MountFolderInto(Library{Version: Version}, "iotgo-test", src, docs, false, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if res.Count != 1 {
		t.Fatalf("count=%d", res.Count)
	}
	n, ok := lib.NoteByID(res.NoteIDs[0])
	if !ok || n.Origin == "" || n.External != "" {
		t.Fatalf("expected origin-only note: %+v", n)
	}
	if err := Validate(lib); err != nil {
		t.Fatal(err)
	}
}

// TestMountDoesNotRewriteUntouchedFile 钉「打开一个目录」的那一条静默承诺：挂载不是把那
// 些 .md 改写成库的规范形。这篇没有 H1（标题是从文件名推的）、行尾是 CRLF，NoteMarkdown
// 重组出来的是另一批字节：修之前挂载把 Baseline 记成了重组文本的哈希，于是第一次保存
// 既把用户盘上那一版重写掉，又在读盘那一侧多报一次「外部改动」。
func TestMountDoesNotRewriteUntouchedFile(t *testing.T) {
	src := t.TempDir()
	path := filepath.Join(src, "mounted.md")
	const onDisk = "keep me\r\n第二行\n"
	if err := os.WriteFile(path, []byte(onDisk), 0o644); err != nil {
		t.Fatal(err)
	}
	docs, _, err := ScanFolderDocs(src)
	if err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	s := NewStore(root, "iotgo-test")
	lib, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	mounted, res, err := MountFolderInto(lib, "iotgo-test", src, docs, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	one, ok := mounted.NoteByID(res.NoteIDs[0])
	if !ok {
		t.Fatal("挂载没留下那一篇")
	}
	if one.Baseline != Hash(onDisk) {
		t.Fatalf("挂载记的基准不是盘上那一版的哈希：%q", one.Baseline)
	}

	saved, err := s.Save(mounted)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != onDisk {
		t.Errorf("挂载后的第一次保存改写了用户盘上的文件：\n got %q\nwant %q", raw, onDisk)
	}
	if ents, _ := os.ReadDir(src); len(ents) != 1 {
		t.Errorf("没人改过的挂载不该在源目录里留下恢复副本，现在有几项：%d", len(ents))
	}
	if ev := s.TakeEvents(); ev.Conflicts != 0 {
		t.Errorf("挂载的一篇不该报冲突：%+v", ev)
	}

	// 闸门只挡「两边都没动过」：在应用里改过的正文必须照旧写回那一支文件，
	// 否则挂载就成了只读。
	if _, err := s.Save(SetBody(saved, one.ID, "keep me\r\n改过的一行\n", testNow)); err != nil {
		t.Fatal(err)
	}
	raw, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "改过的一行") {
		t.Errorf("在应用里改过的正文没写回挂载的那支文件：%q", raw)
	}
}

// TestCopyFolderIntoRewritesAssetRefs 钉导入那一次的改名：正文里「<源文件名>_assets/」那一
// 段前缀必须跟着换成库里落定的名字。不换的话 CopyNoteAssetsBeside 把图复制到了新夹子，
// 正文却还指着源目录那一个——文件明明在，图全碎，而没有任何一处会说一句。比对的是 Save
// 之后盘上那一份，因为真正算路径的是 persistFiles，不能拿导入时自己算的那一份自证。
func TestCopyFolderIntoRewritesAssetRefs(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "one.md"), []byte("# One\n\n看这张\n\n![a](one_assets/pic.png)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	docs, _, err := ScanFolderDocs(src)
	if err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	s := NewStore(root, "iotgo-test")
	lib, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	next, res, err := CopyFolderInto(lib, root, "iotgo-test", src, docs, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := s.Save(next)
	if err != nil {
		t.Fatal(err)
	}
	n, ok := saved.NoteByID(res.NoteIDs[0])
	if !ok || n.External == "" {
		t.Fatalf("导入的一篇没落盘：%+v", n)
	}
	base := strings.TrimSuffix(path.Base(n.External), ".md")
	if !strings.Contains(n.Body, base+AssetsSuffix+"/pic.png") {
		t.Errorf("正文里的附件前缀没换成库里的名字（%s）：%q", base, n.Body)
	}
	if strings.Contains(n.Body, "one_assets/") {
		t.Errorf("旧前缀还留着：%q", n.Body)
	}
	onDisk, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(n.External)))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(onDisk), base+AssetsSuffix+"/pic.png") {
		t.Errorf("写出去的那一份没带上换好的引用：%q", onDisk)
	}
}

// TestSaveImageBesideMountedNote 钉挂载的那一篇插图的位置：正文在库外，那句相对引用就得
// 落在它自己的 .md 旁边。修之前 SaveImage 一律按库内布局往 notes/ 下面写，于是挂载的笔记
// 每插一张图就是一个死链，库里还多出一张没人认领的图。
func TestSaveImageBesideMountedNote(t *testing.T) {
	src := t.TempDir()
	md := filepath.Join(src, "mounted.md")
	if err := os.WriteFile(md, []byte("# Mounted\n\nkeep me\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	docs, _, err := ScanFolderDocs(src)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	s := NewStore(root, "iotgo-test")
	lib, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	mounted, res, err := MountFolderInto(lib, "iotgo-test", src, docs, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := s.Save(mounted)
	if err != nil {
		t.Fatal(err)
	}

	ref, err := SaveImage(root, saved, "iotgo-test", "Mounted", res.NoteIDs[0], encodePNG(t, 40, 30))
	if err != nil {
		t.Fatal(err)
	}
	rel := strings.TrimSuffix(strings.TrimPrefix(ref, "![]("), ")")
	if !strings.HasPrefix(rel, "mounted"+AssetsSuffix+"/") {
		t.Errorf("附件夹该与源文件同名合流：%q", rel)
	}
	// 正文里那一句是相对 .md 解析的：拿挂载那一篇所在的目录去接，必须指到一个真存在的文件。
	if _, err := os.Stat(filepath.Join(filepath.Dir(md), filepath.FromSlash(rel))); err != nil {
		t.Fatalf("引用没落在挂载那一篇旁边（%q）：%v", rel, err)
	}
	// 库里不该多出那张图：写进库就是没人认领的一份副本。
	var stray int
	_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(d.Name(), ".png") {
			stray++
		}
		return nil
	})
	if stray != 0 {
		t.Errorf("挂载的图被写进了库里：%d 张", stray)
	}
}

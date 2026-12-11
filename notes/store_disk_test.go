package notes

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestZipCarriesAssets 钉整本打包跟上了新存储：正文从 External 读，附件夹一起带上，
// 而且解出来之后那一句相对引用还指得着同一支文件。
func TestZipCarriesAssets(t *testing.T) {
	root := t.TempDir()
	s := NewStore(root, "")
	lib, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	// 笔记要先有一个存在的文件夹，否则 Validate 连落盘都不让。
	withFolder, f := NewFolder(lib, "", "机房", testNow)
	next, one := NewNote(withFolder, f.ID, testNow)
	next = SetTitle(next, one.ID, "清单", testNow)
	saved, err := s.Save(next)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := saved.NoteByID(one.ID)
	base := strings.TrimSuffix(filepath.Base(n.External), ".md")
	// 附件夹与 .md 平级同名，而 .md 现在站在分区与目录链下面：手工造现场要按索引里
	// 那条 External 找父目录，硬编码 notes/ 顶层测的就不是库真实的形状了。
	assets := filepath.Join(filepath.Dir(absUnder(root, n.External)), base+AssetsSuffix)
	if err := os.MkdirAll(assets, 0o700); err != nil {
		t.Fatal(err)
	}
	data := encodePNG(t, 40, 30)
	if err := os.WriteFile(filepath.Join(assets, "img-22222222.png"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	// 正文里那句引用要按库里的真实目录名写，否则这条测试在测一个不存在的形状。
	fixed := SetBody(saved, one.ID, "![a]("+base+AssetsSuffix+"/img-22222222.png)", testNow)
	if _, err := s.Save(fixed); err != nil {
		t.Fatal(err)
	}
	raw, err := LibraryZip(root, fixed)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		got[f.Name] = string(body)
	}
	// 导出给人看的是人类名字（不带 ID 尾巴），附件挂在与 .md 同名平级的那一层：两件事
	// 必须同时成立，而库里的目录名带着尾巴——不跟着换正文里那一句，解出来就是打不开的图。
	const mdEntry = "机房/清单.md"
	if _, ok := got[mdEntry]; !ok {
		t.Fatalf("正文条目没带上文件夹：%v", keysOf(got))
	}
	imgEntry := "机房/清单" + AssetsSuffix + "/img-22222222.png"
	if got[imgEntry] != string(data) {
		t.Fatalf("附件没进包或字节不对：%v", keysOf(got))
	}
	if !strings.Contains(got[mdEntry], "清单"+AssetsSuffix+"/img-22222222.png") {
		t.Fatalf("解出来之后引用对不上：%q", got[mdEntry])
	}
	if strings.Contains(got[mdEntry], base+AssetsSuffix) {
		t.Fatalf("库里的名字洩进了导出：%q", got[mdEntry])
	}
}

// TestLibraryFilesReadsFromDisk 钉导出的正文来路：人在外部编辑器里改了那支文件，导出
// 要拿盘上那一版——文件是真本。而 WithDrafts 顶上来的未落盘草稿不能被它盖掉。
func TestLibraryFilesReadsFromDisk(t *testing.T) {
	root := t.TempDir()
	lib, one := saveOne(t, root, "清单", "库里的正文")
	n, _ := lib.NoteByID(one.ID)
	path := filepath.Join(root, filepath.FromSlash(n.External))
	if err := os.WriteFile(path, []byte("# 清单\n\n盘上改过了"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := NewStore(root, "")
	refreshed, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	files := LibraryFiles(root, refreshed)
	if len(files) != 1 || !strings.Contains(files[0].Body, "盘上改过了") {
		t.Fatalf("导出没拿盘上那一版：%#v", files)
	}
	// 没落盘的草稿优先：库写不进去时人更要能把自己写的字拿走。
	draft := WithDrafts(refreshed, func(id string) (string, string, bool) {
		if id != one.ID {
			return "", "", false
		}
		return "清单", "只还在编辑器里", true
	})
	if got := noteContent(root, draft.Notes[0]); !strings.Contains(got, "只还在编辑器里") {
		t.Fatalf("草稿被盘上那份盖掉了：%q", got)
	}
	// 没有库根时退回快照：纯算式单测与还没建过库的那一路还得有东西可写。
	if got := noteContent("", draft.Notes[0]); !strings.Contains(got, "只还在编辑器里") {
		t.Fatalf("空 root 要退回快照正文：%q", got)
	}
}

// TestAdoptLegacyLibrary 钉旧 KV 库并进共享库那一路：内容零丢失、来源标签写上、
// 同正文的篇（每个 app 都种过的那条更新说明）不复制两遍，文件夹按同父同名复用。
func TestAdoptLegacyLibrary(t *testing.T) {
	root := t.TempDir()
	s := NewStore(root, "")
	shared, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	shared, keep := NewNote(shared, "", testNow)
	shared = SetTitle(shared, keep.ID, "共享库里原有的", testNow)
	shared = SetBody(shared, keep.ID, "同一句话", testNow)
	shared, err = s.Save(shared)
	if err != nil {
		t.Fatal(err)
	}

	old := Library{
		Version: Version,
		Folders: []Folder{{ID: "of", Name: "机房", Parent: "", Order: 0}},
		Notes: []Note{
			{ID: "o1", Title: "同正文的一篇", Body: "同一句话", Order: 0},                                      // 与共享库里那篇内容相同 → 不该再种一遍
			{ID: "o2", Title: "旧库里的一篇", Body: "只有旧库有", Folder: "of", Order: 1, Tags: []string{"机房"}}, // 文件夹要跟着搬过来
			{ID: "o3", Title: "空的", Body: "", Order: 2},                                              // 空正文不参与归并：它不是一个内容指纹
		},
	}
	before := fingerprint(shared)
	taken, err := s.Adopt(old, "modsim", testNow)
	if err != nil {
		t.Fatal(err)
	}
	if taken != 2 {
		t.Fatalf("该收两篇（同正文那篇不算）：%d", taken)
	}
	got := s.Snapshot()
	// 原有的那篇一寸都没被动过。
	if !slices.Equal(before, fingerprint(keepTwo(got, keep.ID))) {
		t.Fatal("并入旧库时把共享库里原有的那篇改了")
	}
	n2, ok := got.NoteByID("o2")
	if !ok {
		t.Fatal("旧库里那篇没进来")
	}
	if AppTagOf(n2.Tags) != "modsim" || !slices.Contains(n2.Tags, "机房") {
		t.Fatalf("来源标签或普通标签没写上：%#v", n2.Tags)
	}
	if _, ok := got.FolderByID(n2.Folder); !ok {
		t.Fatalf("文件夹没跟着搬过来：%q", n2.Folder)
	}
	if !s.HasFile("o2") {
		t.Fatal("旧库里那篇没落成正文文件")
	}
	// 再 Adopt 一遍（墓碑写失败、或人从备份里又拷回来）：不该多出第二份。
	again, err := s.Adopt(old, "modsim", testNow)
	if err != nil {
		t.Fatal(err)
	}
	if again != 0 {
		t.Fatalf("第二遍一篇都不该收：%d", again)
	}
	// 落盘的索引读得回来，而且每一篇都有文件。
	after := NewStore(root, "")
	reloaded, err := after.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.Notes) != len(got.Notes) {
		t.Fatalf("重读与快照不一致：%d vs %d", len(reloaded.Notes), len(got.Notes))
	}
	for _, n := range reloaded.Notes {
		if !after.HasFile(n.ID) {
			t.Errorf("%q 在索引里而没有文件：%q", n.Title, n.External)
		}
	}
}

// TestLoadWithoutRootIsSilent 钉「没有库根」那一条静默语义：纯单测与没解析出数据目录的
// 环境都走它，既不炸也不把警告糊在屏幕上。
func TestLoadWithoutRootIsSilent(t *testing.T) {
	s := NewStore("", "")
	if _, err := s.Load(Migration{}); !errorIs(err, ErrNoStore) {
		t.Fatalf("Load 要回 ErrNoStore：%v", err)
	}
	if _, err := s.Save(Library{Version: Version}); !errorIs(err, ErrNoStore) {
		t.Fatalf("Save 要静默：%v", err)
	}
	if _, err := s.Adopt(Library{Version: Version}, "x", testNow); !errorIs(err, ErrNoStore) {
		t.Fatalf("Adopt 要静默：%v", err)
	}
	if s.NotesDir() != "" || s.Root() != "" {
		t.Fatal("没有库根时不能给出任何路径")
	}
}

// TestRefreshSurvivesDeletedIndex 钉索引被删（手滑、网盘冲突）那一次：不能读成空库，
// 否则下一次保存会把每一篇都当成「我们删了它」清进回收站。
func TestRefreshSurvivesDeletedIndex(t *testing.T) {
	root := t.TempDir()
	lib, one := saveOne(t, root, "留着", "正文")
	s := NewStore(root, "")
	if _, err := s.Load(Migration{}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, IndexName)); err != nil {
		t.Fatal(err)
	}
	got, err := s.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got.NoteByID(one.ID); !ok {
		t.Fatal("索引没了就丢掉快照里的篇")
	}
	// 文件都还在：下一次保存要把索引重建回去，一篇都不能少。
	saved, err := s.Save(SetPinned(got, one.ID, true))
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Notes) != 1 {
		t.Fatalf("重建索引时丢了篇：%#v", saved.Notes)
	}
	n, _ := saved.NoteByID(one.ID)
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(n.External))); err != nil {
		t.Fatalf("正文文件不该被动过：%v", err)
	}
	_ = lib
}

// TestIndexIsPlainJSON 钉索引那个文件是人能读能改的：一条 JSON、缩进两格、字段名与
// 结构体一致。这是「库在磁盘」的一部分——出问题时人该能自己看一眼。
func TestIndexIsPlainJSON(t *testing.T) {
	root := t.TempDir()
	if _, one := saveOne(t, root, "清单", "正文"); true {
		raw, err := os.ReadFile(filepath.Join(root, IndexName))
		if err != nil {
			t.Fatal(err)
		}
		var dump struct {
			Version int `json:"version"`
			Notes   []struct {
				ID       string `json:"id"`
				Title    string `json:"title"`
				External string `json:"external"`
				Baseline string `json:"baseline"`
			} `json:"notes"`
		}
		if err := json.Unmarshal(raw, &dump); err != nil {
			t.Fatalf("索引不是能读的 JSON：%v\n%s", err, raw)
		}
		if dump.Version != Version || len(dump.Notes) != 1 || dump.Notes[0].ID != one.ID {
			t.Fatalf("索引内容不对：%s", raw)
		}
		if dump.Notes[0].External == "" || dump.Notes[0].Baseline == "" {
			t.Fatalf("索引里要有 External 与 Baseline：%s", raw)
		}
		if !bytes.Contains(raw, []byte("\n  \"version\"")) {
			t.Fatalf("索引该是缩进过的（人要能读）：%s", raw)
		}
	}
}

// fingerprint 拿一组「标题 + 正文哈希」当一篇篇内容的指纹，用来比迁移前后有没有丢字。
func fingerprint(l Library) []string {
	out := make([]string, 0, len(l.Notes))
	for _, n := range l.Notes {
		out = append(out, n.Title+"\x00"+Hash(n.Body))
	}
	slices.Sort(out)
	return out
}

// keepTwo 只留点名那一篇，给「原有的那一版没被动过」那条比对用。
func keepTwo(l Library, id string) Library {
	out := Library{Version: l.Version}
	for _, n := range l.Notes {
		if n.ID == id {
			out.Notes = append(out.Notes, n)
		}
	}
	return out
}

func namesOf(entries []os.DirEntry) []string {
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

// keysOf 把一张表的键排好说出来，只为失败时那一句能逐字比对。值类型不限：草稿那张
// 表装的是 DraftRecord，报错时要看的同样只是哪几个 ID 在里面。
func keysOf[V any](m map[string]V) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// errorIs 就是 errors.Is：测试里那三行「要静默」读成一句话比每行套一层包名便宜。
func errorIs(err, target error) bool { return errors.Is(err, target) }

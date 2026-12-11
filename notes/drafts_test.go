package notes

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestDraftRoundTrip 钉落盘-回读-丢弃这一整圈。草稿是「崩在两次自动保存之间」唯一的
// 凭据，中间任何一环悄悄失效，人都只会觉得「我明明写过」。
func TestDraftRoundTrip(t *testing.T) {
	root := t.TempDir()
	if err := EnsureDirs(root); err != nil {
		t.Fatal(err)
	}
	id := "aabbccddeeff0011"
	at := time.Now().UTC().Truncate(time.Second)
	if err := SaveDraft(root, id, DraftRecord{Text: "写到一半的清单", UpdatedAt: at, Window: "10.0.0.8"}); err != nil {
		t.Fatal(err)
	}
	got, stuck := LoadDrafts(root)
	if len(stuck) != 0 {
		t.Fatalf("一份好好的草稿被当成读不动：%v", stuck)
	}
	d, ok := got[id]
	if !ok {
		t.Fatalf("草稿没读回来：%v", keysOf(got))
	}
	if d.Text != "写到一半的清单" || d.Window != "10.0.0.8" || !d.UpdatedAt.Equal(at) {
		t.Fatalf("读回来的不是写出去的那一份：%+v", d)
	}
	// 原子替换不该在 .drafts/ 留下临时文件（那与在 notes/ 留一份同样烦，只是没人看见）。
	entries, err := os.ReadDir(filepath.Join(root, DraftsDirName))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || strings.Contains(entries[0].Name(), ".tmp-") {
		t.Fatalf(".drafts/ 里多出了东西：%v", namesOf(entries))
	}
	if err := DropDraft(root, id); err != nil {
		t.Fatal(err)
	}
	if again, _ := LoadDrafts(root); len(again) != 0 {
		t.Fatalf("丢弃后还在：%v", keysOf(again))
	}
	// 丢弃一篇没有的草稿不算失败：noteFlush 每存一次都要清一遍。
	if err := DropDraft(root, id); err != nil {
		t.Errorf("丢弃一份不存在的草稿不该报错：%v", err)
	}
}

// TestDraftsNeverBecomeNotes 钉那条「.drafts 以点开头，孤儿扫描不看它」：草稿落进库
// 会变成一篇谁也没写过的笔记，而它的内容正是已经在那一篇里没存上的那一版。
func TestDraftsNeverBecomeNotes(t *testing.T) {
	root := t.TempDir()
	lib, one := saveOne(t, root, "端口清单", "10.0.0.8 用 502")
	if err := SaveDraft(root, one.ID, DraftRecord{Text: "崩之前那一段", UpdatedAt: testNow}); err != nil {
		t.Fatal(err)
	}
	s := NewStore(root, "")
	read, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	if len(read.Notes) != len(lib.Notes) {
		t.Fatalf("库里多出了篇（草稿被当孤儿收进来了？）：%d vs %d", len(read.Notes), len(lib.Notes))
	}
	ev := s.TakeEvents()
	if ev.Drafts != 1 {
		t.Errorf("Events.Drafts = %d，想要 1", ev.Drafts)
	}
	drafts := s.TakeDrafts()
	if drafts[one.ID].Text != "崩之前那一段" {
		t.Errorf("TakeDrafts 没给那一份：%+v", drafts)
	}
	// 取走即清：恢复提示只该问一次，否则每轮重画都弹已经回答过的那一句。
	if again := s.TakeDrafts(); len(again) != 0 {
		t.Errorf("TakeDrafts 第二次还给东西：%+v", again)
	}
	// notes/ 里只有那支 .md，没有 .drafts 也没有草稿影子。
	stored, _ := lib.NoteByID(one.ID)
	want := filepath.Base(filepath.FromSlash(stored.External))
	if want == "" {
		t.Fatal("那一篇没落盘（External 是空的），这个用例就白跑了")
	}
	entries, err := os.ReadDir(filepath.Join(root, NotesDirName))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != want && e.Name() != strings.TrimSuffix(want, ".md")+AssetsSuffix {
			t.Errorf("notes/ 里多出了一个 %q", e.Name())
		}
	}
}

// TestLoadDraftsGatesOversized 钉恢复项过 MaxNotePayload 闸门：超限的那份丢掉并计入
// Stuck。让人点一下「接回」然后报「这篇太大了保存不了」，比根本不给他那个按钮坏得多。
func TestLoadDraftsGatesOversized(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, DraftsDirName), 0o700); err != nil {
		t.Fatal(err)
	}
	blob, err := json.Marshal(DraftRecord{Text: strings.Repeat("写", MaxNotePayload/3+1), UpdatedAt: testNow})
	if err != nil {
		t.Fatal(err)
	}
	huge := filepath.Join(root, DraftsDirName, "ffff00001111.json")
	if err := os.WriteFile(huge, blob, 0o600); err != nil {
		t.Fatal(err)
	}
	// 半截 JSON 的那一份：坏一个不该挡其余的。
	if err := os.WriteFile(filepath.Join(root, DraftsDirName, "eeee00002222.json"), []byte(`{"Text":"断`), 0o600); err != nil {
		t.Fatal(err)
	}
	// 空正文不算「一版没存下来的编辑」，顺手清掉。
	if err := os.WriteFile(filepath.Join(root, DraftsDirName, "dddd00003333.json"), []byte(`{"Text":""}`), 0o600); err != nil {
		t.Fatal(err)
	}
	// 正常那一份。
	if err := SaveDraft(root, "aaaa00004444", DraftRecord{Text: "还行", UpdatedAt: testNow}); err != nil {
		t.Fatal(err)
	}

	got, stuck := LoadDrafts(root)
	if len(got) != 1 || got["aaaa00004444"].Text != "还行" {
		t.Fatalf("只有那一份该留下：%+v", got)
	}
	if len(stuck) != 2 {
		t.Fatalf("超限与读坏的那两份都该报出来：%v", stuck)
	}
	// 被闸掉的文件已从盘上清走：留着它下一轮启动还会算进 Stuck，那句警告就永远说不完。
	for _, name := range []string{"ffff00001111.json", "dddd00003333.json"} {
		if _, err := os.Stat(filepath.Join(root, DraftsDirName, name)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s 该被清掉（%v）", name, err)
		}
	}
	// 没有库根时静默：纯算式单测与没解析出数据目录的环境都走这一条。
	if m, s := LoadDrafts(""); m != nil || s != nil {
		t.Errorf("没有库根时 LoadDrafts = (%v, %v)，想要 (nil, nil)", m, s)
	}
}

// TestSaveDraftRefusesTraversal 钉那条 ID 闸门：草稿名直接进文件系统，而索引是可以被
// 人手改的 JSON——一个 "../../app" 就能让「存一份草稿」变成「写库根外面」。
func TestSaveDraftRefusesTraversal(t *testing.T) {
	root := t.TempDir()
	for _, id := range []string{"", "../evil", `..\\evil`, "a.b", strings.Repeat("x", 65), "./x"} {
		if err := SaveDraft(root, id, DraftRecord{Text: "字", UpdatedAt: testNow}); err == nil {
			t.Errorf("SaveDraft(%q) 该报错", id)
		}
		if err := DropDraft(root, id); err == nil {
			t.Errorf("DropDraft(%q) 该报错", id)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "evil.json")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("库根外面被写了东西：%v", err)
	}
	if err := SaveDraft("", "aabb", DraftRecord{Text: "字"}); !errors.Is(err, ErrNoRoot) {
		t.Errorf("没有库根时要回 ErrNoRoot：%v", err)
	}
	// 超上限的一篇存草稿也是白存（恢复时过不了 Validate），直接拒。
	if err := SaveDraft(root, "aabbccddeeff", DraftRecord{Text: strings.Repeat("字", MaxNotePayload+1)}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("超上限该回 ErrTooLarge：%v", err)
	}
}

// TestLibraryZipExcludesDrafts 钉整本打包里没有 .drafts：恢复记录是本机的状态，不是
// 文稿内容，拷给别人只会让人多删一次（也顺带钉住「导出只走库里的篇」那一条实现）。
func TestLibraryZipExcludesDrafts(t *testing.T) {
	root := t.TempDir()
	lib, one := saveOne(t, root, "端口清单", "10.0.0.8 用 502")
	if err := SaveDraft(root, one.ID, DraftRecord{Text: "没存的那一版", UpdatedAt: testNow}); err != nil {
		t.Fatal(err)
	}
	blob, err := LibraryZip(root, lib)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(blob), int64(len(blob)))
	if err != nil {
		t.Fatal(err)
	}
	if len(zr.File) == 0 {
		t.Fatal("整本包里一篇都没有")
	}
	for _, f := range zr.File {
		if strings.Contains(f.Name, DraftsDirName) {
			t.Errorf("整本包里带上了草稿：%s", f.Name)
		}
		if strings.Contains(f.Name, "没存的那一版") {
			t.Errorf("未存的那一版混进了正文导出：%s", f.Name)
		}
	}
}
